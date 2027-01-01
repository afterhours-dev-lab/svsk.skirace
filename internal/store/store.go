// Package store keeps the races in memory and saves every change to disk.
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/afterhours-dev-lab/svsk.skirace/internal/race"
)

const (
	undoLimit      = 100
	backupLimit    = 50
	backupInterval = time.Minute
)

var (
	// ErrConflict means the race was changed elsewhere since it was read.
	ErrConflict = errors.New("Das Rennen wurde in einem anderen Fenster geändert. Der aktuelle Stand wurde geladen.")
	ErrNotFound = errors.New("Das Rennen gibt es nicht mehr.")
	ErrNoUndo   = errors.New("Es gibt nichts rückgängig zu machen.")
	// ErrSave wraps every problem with writing to disk.
	ErrSave = errors.New("Speichern ist fehlgeschlagen")
)

// Store is safe for concurrent use. Races are never modified once stored, so
// snapshots can be shared without copying.
type Store struct {
	mu       sync.Mutex
	dir      string
	docs     map[string]*doc
	current  string
	warnings []string
	changed  chan struct{} // closed and replaced on every change
}

type doc struct {
	race       race.Race
	savedAt    time.Time
	undo       []race.Race
	lastBackup time.Time
	reveal     int // see Live.Reveal
}

// Summary describes one race in the race list.
type Summary struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Teams       int       `json:"teams"`
	RunsEntered int       `json:"runsEntered"`
	RunsTotal   int       `json:"runsTotal"`
	SavedAt     time.Time `json:"savedAt"`
}

// State is everything the management page needs.
type State struct {
	Races     []Summary      `json:"races"`
	Race      race.Race      `json:"race"`
	Rev       int64          `json:"rev"`
	SavedAt   time.Time      `json:"savedAt"`
	CanUndo   bool           `json:"canUndo"`
	Standings race.Standings `json:"standings"`
	DataDir   string         `json:"dataDir"`
	Warnings  []string       `json:"warnings"`
	Reveal    int            `json:"reveal"` // see Live.Reveal
}

// Open loads all races from dir and creates a first race if there is none.
// Files that cannot be read are left untouched and reported as warnings.
func Open(dir string) (*Store, error) {
	s := &Store{dir: dir, docs: map[string]*doc{}, warnings: []string{}, changed: make(chan struct{})}
	for _, d := range []string{s.racesDir(), s.backupDir()} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, err
		}
	}
	paths, err := filepath.Glob(filepath.Join(s.racesDir(), "*.json"))
	if err != nil {
		return nil, err
	}
	for _, p := range paths {
		name := filepath.Base(p)
		data, err := os.ReadFile(p)
		if err != nil {
			s.warnings = append(s.warnings, fmt.Sprintf("%s konnte nicht gelesen werden.", name))
			continue
		}
		f, err := Decode(data)
		if err == nil && f.Race.ID+".json" != name {
			err = errors.New("Der Dateiname passt nicht zum Rennen.")
		}
		if err != nil {
			s.warnings = append(s.warnings, fmt.Sprintf("%s wurde nicht geladen: %v", name, err))
			continue
		}
		s.docs[f.Race.ID] = &doc{race: f.Race, savedAt: f.SavedAt}
	}
	id, err := os.ReadFile(s.currentFile())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	s.current = strings.TrimSpace(string(id))
	if s.docs[s.current] == nil {
		if err := s.selectAny(); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// State returns the selected race together with the race list.
func (s *Store) State() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state()
}

func (s *Store) state() State {
	d := s.docs[s.current]
	st := State{Race: d.race, Rev: d.rev(), SavedAt: d.savedAt, CanUndo: len(d.undo) > 0,
		Standings: race.Score(d.race), DataDir: s.dir, Warnings: s.warnings, Reveal: d.reveal}
	for _, d := range s.docs {
		st.Races = append(st.Races, d.summary())
	}
	slices.SortFunc(st.Races, func(a, b Summary) int {
		return strings.Compare(strings.ToLower(a.Name)+a.ID, strings.ToLower(b.Name)+b.ID)
	})
	return st
}

func (d *doc) summary() Summary { return summarize(d.race, d.savedAt) }

func summarize(r race.Race, at time.Time) Summary {
	st := race.Score(r)
	return Summary{ID: r.ID, Name: r.Name, Teams: len(r.Teams), RunsEntered: st.RunsEntered, RunsTotal: st.RunsTotal, SavedAt: at}
}

// Update replaces the selected race. rev must be the revision the change is
// based on.
func (s *Store) Update(r race.Race, rev int64) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.docs[s.current]
	if r.ID != s.current || rev != d.rev() {
		return s.state(), ErrConflict
	}
	if err := r.Normalize(); err != nil {
		return s.state(), err
	}
	r.Renumber(d.race)
	return s.replace(d, r, false)
}

// Undo takes back the last change of the selected race.
func (s *Store) Undo() (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.docs[s.current]
	if len(d.undo) == 0 {
		return s.state(), ErrNoUndo
	}
	rest := d.undo[:len(d.undo)-1]
	st, err := s.replace(d, d.undo[len(d.undo)-1], false)
	if err != nil {
		return st, err
	}
	d.undo = rest
	return s.state(), nil
}

// Create adds an empty race and selects it.
func (s *Store) Create(name string) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.add(newRace(name)); err != nil {
		return s.state(), err
	}
	return s.state(), nil
}

// Select switches to another race.
func (s *Store) Select(id string) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.docs[id] == nil {
		return s.state(), ErrNotFound
	}
	err := s.setCurrent(id)
	return s.state(), err
}

// Delete moves a race to the backup folder.
func (s *Store) Delete(id string) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.docs[id]
	if d == nil {
		return s.state(), ErrNotFound
	}
	if err := s.backup(d); err != nil {
		return s.state(), err
	}
	if err := os.Remove(s.raceFile(id)); err != nil {
		return s.state(), fmt.Errorf("%w: %v", ErrSave, err)
	}
	delete(s.docs, id)
	if s.current != id {
		return s.state(), nil
	}
	if err := s.selectAny(); err != nil {
		// Without any race the program has nothing to show.
		s.docs[id], s.current = d, id
		return s.state(), err
	}
	return s.state(), nil
}

// Preview describes an import before anything is changed. Existing is set if
// the race is already there.
type Preview struct {
	Incoming Summary  `json:"incoming"`
	Existing *Summary `json:"existing"`
}

// Preview checks a backup file without importing it.
func (s *Store) Preview(data []byte) (Preview, error) {
	f, err := Decode(data)
	if err != nil {
		return Preview{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p := Preview{Incoming: summarize(f.Race, f.SavedAt)}
	if d := s.docs[f.Race.ID]; d != nil {
		sum := d.summary()
		p.Existing = &sum
	}
	return p, nil
}

// Import adds the race from a backup file and selects it. With replace, an
// existing race with the same ID is overwritten, which Undo can take back.
// Without it, the race is added as a copy.
func (s *Store) Import(data []byte, replace bool) (State, error) {
	f, err := Decode(data)
	if err != nil {
		return s.State(), err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.docs[f.Race.ID]
	if d == nil {
		err = s.add(f.Race)
	} else if replace {
		if _, err = s.replace(d, f.Race, true); err == nil {
			err = s.setCurrent(f.Race.ID)
		}
	} else {
		f.Race.ID = newID()
		for n := 2; s.hasName(f.Race.Name); n++ {
			base := strings.TrimSuffix(f.Race.Name, fmt.Sprintf(" (%d)", n-1))
			f.Race.Name = fmt.Sprintf("%s (%d)", base, n)
		}
		if err = f.Race.Normalize(); err == nil {
			err = s.add(f.Race)
		}
	}
	return s.state(), err
}

func (s *Store) hasName(name string) bool {
	for _, d := range s.docs {
		if d.race.Name == name {
			return true
		}
	}
	return false
}

// replace saves r as the new content of d and remembers the old one for Undo.
func (s *Store) replace(d *doc, r race.Race, forceBackup bool) (State, error) {
	if forceBackup || time.Since(d.lastBackup) >= backupInterval {
		if err := s.backup(d); err != nil {
			return s.state(), err
		}
	}
	at, err := s.write(r, d.savedAt)
	if err != nil {
		return s.state(), err
	}
	d.undo = append(d.undo, d.race)
	if len(d.undo) > undoLimit {
		d.undo = slices.Clone(d.undo[1:])
	}
	d.race, d.savedAt = r, at
	s.notify()
	return s.state(), nil
}

func (s *Store) add(r race.Race) error {
	if err := r.Normalize(); err != nil {
		return err
	}
	at, err := s.write(r, time.Time{})
	if err != nil {
		return err
	}
	s.docs[r.ID] = &doc{race: r, savedAt: at}
	return s.setCurrent(r.ID)
}

// selectAny selects the most recently saved race, or a new one if none is left.
func (s *Store) selectAny() error {
	var best *doc
	for _, d := range s.docs {
		if best == nil || d.savedAt.After(best.savedAt) {
			best = d
		}
	}
	if best == nil {
		return s.add(newRace("Neues Rennen"))
	}
	return s.setCurrent(best.race.ID)
}

func (s *Store) setCurrent(id string) error {
	if err := writeAtomic(s.currentFile(), []byte(id+"\n")); err != nil {
		return fmt.Errorf("%w: %v", ErrSave, err)
	}
	s.current = id
	s.notify()
	return nil
}

// write saves r and returns the saved time, which is always later than prev.
func (s *Store) write(r race.Race, prev time.Time) (time.Time, error) {
	now := time.Now().Truncate(time.Millisecond)
	if !now.After(prev) {
		now = prev.Add(time.Millisecond)
	}
	data, err := encode(r, now)
	if err == nil {
		err = writeAtomic(s.raceFile(r.ID), data)
	}
	if err != nil {
		return now, fmt.Errorf("%w: %v", ErrSave, err)
	}
	return now, nil
}

// backup writes the current content of d to the backup folder and removes the
// oldest backups of that race beyond the limit.
func (s *Store) backup(d *doc) error {
	now := time.Now()
	data, err := encode(d.race, d.savedAt)
	if err == nil {
		name := d.race.ID + "-" + now.Format("20060102-150405.000") + ".json"
		err = writeAtomic(filepath.Join(s.backupDir(), name), data)
	}
	if err != nil {
		return fmt.Errorf("%w: %v", ErrSave, err)
	}
	d.lastBackup = now
	old, _ := filepath.Glob(filepath.Join(s.backupDir(), d.race.ID+"-*.json"))
	slices.Sort(old)
	for len(old) > backupLimit {
		os.Remove(old[0]) // a leftover backup does no harm
		old = old[1:]
	}
	return nil
}

func encode(r race.Race, at time.Time) ([]byte, error) {
	return json.MarshalIndent(File{Format: fileFormat, Version: fileVersion, SavedAt: at, Race: r}, "", "  ")
}

func (s *Store) racesDir() string          { return filepath.Join(s.dir, "rennen") }
func (s *Store) backupDir() string         { return filepath.Join(s.dir, "sicherungen") }
func (s *Store) currentFile() string       { return filepath.Join(s.dir, "aktuelles-rennen.txt") }
func (s *Store) raceFile(id string) string { return filepath.Join(s.racesDir(), id+".json") }

// rev identifies the saved content. It comes from the saved time, so it stays the
// same across a restart and a page that was open meanwhile can still save.
func (d *doc) rev() int64 { return d.savedAt.UnixMilli() }

func newID() string {
	b := make([]byte, 8)
	rand.Read(b) // never fails
	return hex.EncodeToString(b)
}

func newRace(name string) race.Race {
	r := race.Race{ID: newID(), Name: name, Sky: race.SkyDay, RacersPerTeam: 3, RunsPerRacer: 2}
	for _, c := range []string{"#2a78d6", "#c2570c", "#0f8a5f"} {
		r.Teams = append(r.Teams, race.Team{ID: newID(), Color: c})
	}
	return r
}
