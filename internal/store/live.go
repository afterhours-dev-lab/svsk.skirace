package store

import (
	"errors"

	"github.com/afterhours-dev-lab/svsk.skirace/internal/race"
)

// Live is what the live view shows.
type Live struct {
	Race      race.Race      `json:"race"`
	Standings race.Standings `json:"standings"`
	Latest    *race.RunRef   `json:"latest"`
	// Reveal is 0 normally. During the award ceremony only teams whose rank is
	// Reveal or worse are shown, so it counts down to 1.
	Reveal int `json:"reveal"`
}

// Live returns the selected race and a channel that is closed on the next
// change.
func (s *Store) Live() (Live, <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.docs[s.current]
	return Live{Race: d.race, Standings: race.Score(d.race), Latest: d.race.Latest(), Reveal: d.reveal}, s.changed
}

func (s *Store) notify() {
	close(s.changed)
	s.changed = make(chan struct{})
}

// RevealStart begins the award ceremony with all ranked teams hidden.
func (s *Store) RevealStart() (State, error) {
	return s.setReveal(func(ranks []int, _ int) (int, error) {
		if len(ranks) == 0 {
			return 0, errors.New("Es gibt noch keine Rangliste.")
		}
		return ranks[len(ranks)-1] + 1, nil
	})
}

// RevealNext uncovers the next better rank. Teams sharing it appear together.
func (s *Store) RevealNext() (State, error) {
	return s.setReveal(func(ranks []int, now int) (int, error) {
		if now == 0 {
			return 0, errors.New("Die Siegerehrung läuft nicht.")
		}
		next := now
		for _, r := range ranks {
			if r < now {
				next = r
			}
		}
		return next, nil
	})
}

// RevealStop ends the award ceremony.
func (s *Store) RevealStop() (State, error) {
	return s.setReveal(func([]int, int) (int, error) { return 0, nil })
}

// setReveal passes the ranks in ascending order and the current value to f.
func (s *Store) setReveal(f func(ranks []int, now int) (int, error)) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.docs[s.current]
	var ranks []int
	for _, e := range race.Score(d.race).Entries {
		if e.Rank > 0 {
			ranks = append(ranks, e.Rank)
		}
	}
	next, err := f(ranks, d.reveal)
	if err == nil {
		d.reveal = next
		s.notify()
	}
	return s.state(), err
}
