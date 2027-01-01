package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/afterhours-dev-lab/svsk.skirace/internal/race"
)

func open(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// edit returns a deep copy, as the server gets it from the page.
func edit(t *testing.T, r race.Race, f func(*race.Race)) race.Race {
	t.Helper()
	var c race.Race
	data, _ := json.Marshal(r)
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	f(&c)
	return c
}

func setTime(x race.Time) func(*race.Race) {
	return func(r *race.Race) { r.Teams[0].Racers[0].Runs[0] = race.Run{Status: race.StatusOK, Time: x} }
}

func firstTime(s State) race.Time { return s.Race.Teams[0].Racers[0].Runs[0].Time }

func update(t *testing.T, s *Store, f func(*race.Race)) State {
	t.Helper()
	st := s.State()
	st, err := s.Update(edit(t, st.Race, f), st.Rev)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestChangesSurviveRestart(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	update(t, s, setTime(7234))
	if got := firstTime(open(t, dir).State()); got != 7234 {
		t.Errorf("time after restart = %d", got)
	}
}

func TestOpenPageCanSaveAfterRestart(t *testing.T) {
	dir := t.TempDir()
	before := update(t, open(t, dir), setTime(7000))
	st, err := open(t, dir).Update(edit(t, before.Race, setTime(8000)), before.Rev)
	if err != nil || firstTime(st) != 8000 || st.Rev <= before.Rev {
		t.Errorf("time = %d, rev %d after %d, err = %v", firstTime(st), st.Rev, before.Rev, err)
	}
}

func TestConflictKeepsNewerChange(t *testing.T) {
	s := open(t, t.TempDir())
	old := s.State()
	update(t, s, setTime(7000))
	st, err := s.Update(edit(t, old.Race, setTime(8000)), old.Rev)
	if !errors.Is(err, ErrConflict) || firstTime(st) != 7000 {
		t.Errorf("err = %v, time = %d", err, firstTime(st))
	}
}

func TestUndo(t *testing.T) {
	s := open(t, t.TempDir())
	update(t, s, setTime(7000))
	update(t, s, setTime(8000))
	for _, want := range []race.Time{7000, 0} {
		st, err := s.Undo()
		if err != nil || firstTime(st) != want {
			t.Errorf("undo: time = %d, err = %v, want %d", firstTime(st), err, want)
		}
	}
	if _, err := s.Undo(); !errors.Is(err, ErrNoUndo) {
		t.Errorf("err = %v", err)
	}
}

func export(t *testing.T, s *Store) []byte {
	t.Helper()
	data, err := os.ReadFile(s.raceFile(s.State().Race.ID))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestImportReplaceAndUndo(t *testing.T) {
	s := open(t, t.TempDir())
	update(t, s, setTime(7000))
	data := export(t, s)
	update(t, s, setTime(8000))

	p, err := s.Preview(data)
	if err != nil || p.Existing == nil || p.Incoming.RunsEntered != 1 {
		t.Fatalf("preview = %+v, err = %v", p, err)
	}
	st, err := s.Import(data, true)
	if err != nil || firstTime(st) != 7000 || len(st.Races) != 1 {
		t.Fatalf("import: time = %d, races = %d, err = %v", firstTime(st), len(st.Races), err)
	}
	if st, _ = s.Undo(); firstTime(st) != 8000 {
		t.Errorf("undo of import: time = %d", firstTime(st))
	}
}

func TestImportAsCopyAndOnOtherComputer(t *testing.T) {
	s := open(t, t.TempDir())
	update(t, s, setTime(7000))
	data := export(t, s)
	update(t, s, setTime(8000))
	st, err := s.Import(data, false)
	if err != nil || len(st.Races) != 2 || firstTime(st) != 7000 || st.Race.Name != "Neues Rennen (2)" {
		t.Errorf("copy: %q, %d races, time %d, err %v", st.Race.Name, len(st.Races), firstTime(st), err)
	}
	other := open(t, t.TempDir())
	if st, err = other.Import(data, false); err != nil || firstTime(st) != 7000 || len(st.Races) != 2 {
		t.Errorf("other computer: %d races, time %d, err %v", len(st.Races), firstTime(st), err)
	}
}

func TestImportRejectsBadFiles(t *testing.T) {
	s := open(t, t.TempDir())
	good := string(export(t, s))
	id := s.State().Race.ID
	bad := map[string]string{
		"not json":   "hello",
		"truncated":  good[:len(good)/2],
		"other json": `{"a":1}`,
		"newer":      strings.Replace(good, `"version": 1`, `"version": 2`, 1),
		"bad path":   strings.Replace(good, id, "../../evil", 1),
		"bad time":   strings.Replace(good, `"status": ""`, `"status": "ok"`, 1),
		"bad color":  strings.Replace(good, "#2a78d6", "red;x", 1),
		"bad type":   strings.Replace(good, `"racersPerTeam": 3`, `"racersPerTeam": "x"`, 1),
	}
	for name, data := range bad {
		if data == good {
			t.Errorf("%s: test data unchanged", name)
		}
		if _, err := s.Import([]byte(data), true); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if st := s.State(); len(st.Races) != 1 || st.CanUndo {
		t.Error("a rejected file changed the data")
	}
	if _, err := s.Preview([]byte("\xef\xbb\xbf" + good)); err != nil {
		t.Errorf("file with byte order mark: %v", err)
	}
}

func TestDeleteKeepsBackup(t *testing.T) {
	s := open(t, t.TempDir())
	id := s.State().Race.ID
	st, err := s.Delete(id)
	if err != nil || len(st.Races) != 1 || st.Race.ID == id {
		t.Fatalf("state = %+v, err = %v", st.Races, err)
	}
	files, _ := filepath.Glob(filepath.Join(s.backupDir(), id+"-*.json"))
	if len(files) != 1 {
		t.Fatalf("%d backups", len(files))
	}
	data, _ := os.ReadFile(files[0])
	if st, err = s.Import(data, false); err != nil || st.Race.ID != id {
		t.Errorf("backup not importable: %v", err)
	}
}

func TestDamagedFileIsReportedAndKept(t *testing.T) {
	dir := t.TempDir()
	open(t, dir)
	path := filepath.Join(dir, "rennen", "kaputt.json")
	os.WriteFile(path, []byte("{"), 0o644)
	if st := open(t, dir).State(); len(st.Warnings) != 1 || len(st.Races) != 1 {
		t.Errorf("state = %+v", st)
	}
	if data, _ := os.ReadFile(path); string(data) != "{" {
		t.Error("damaged file was changed")
	}
}

func TestLoweringCountsKeepsData(t *testing.T) {
	s := open(t, t.TempDir())
	update(t, s, func(r *race.Race) { r.Teams[0].Racers[2].Name = "Anna" })
	update(t, s, func(r *race.Race) { r.RacersPerTeam = 1 })
	st := update(t, s, func(r *race.Race) { r.RacersPerTeam = 3 })
	if st.Race.Teams[0].Racers[2].Name != "Anna" {
		t.Error("racer was lost")
	}
}

func TestBackupsAreLimited(t *testing.T) {
	s := open(t, t.TempDir())
	d := s.docs[s.current]
	for i := range backupLimit + 5 {
		name := d.race.ID + "-20000101-0000" + string(rune('0'+i/10)) + string(rune('0'+i%10)) + ".000.json"
		os.WriteFile(filepath.Join(s.backupDir(), name), nil, 0o644)
	}
	if err := s.backup(d); err != nil {
		t.Fatal(err)
	}
	if files, _ := os.ReadDir(s.backupDir()); len(files) != backupLimit {
		t.Errorf("%d backups", len(files))
	}
}
