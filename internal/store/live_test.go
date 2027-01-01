package store

import (
	"testing"

	"github.com/afterhours-dev-lab/svsk.skirace/internal/race"
)

func TestReveal(t *testing.T) {
	s := open(t, t.TempDir())
	if _, err := s.RevealStart(); err == nil {
		t.Error("started without a ranking")
	}
	if _, err := s.RevealNext(); err == nil {
		t.Error("continued without a start")
	}
	// The first two teams are equally far from the average and share rank 2.
	update(t, s, func(r *race.Race) {
		for i, x := range []race.Time{7000, 7200, 7100} {
			r.Teams[i].Racers[0].Runs[0] = race.Run{Status: race.StatusOK, Time: x}
		}
	})
	st, err := s.RevealStart()
	if err != nil || st.Reveal != 3 {
		t.Errorf("start: %d, %v", st.Reveal, err)
	}
	for _, want := range []int{2, 1, 1} {
		if st, err = s.RevealNext(); err != nil || st.Reveal != want {
			t.Errorf("next: %d, %v, want %d", st.Reveal, err, want)
		}
	}
	if st, _ = s.RevealStop(); st.Reveal != 0 {
		t.Errorf("stop: %d", st.Reveal)
	}
}

func TestLiveSignalsChanges(t *testing.T) {
	s := open(t, t.TempDir())
	actions := map[string]func(){
		"update": func() { update(t, s, setTime(7000)) },
		"undo":   func() { s.Undo() },
		"create": func() { s.Create("B") },
		"reveal": func() { s.RevealStop() },
	}
	for name, do := range actions {
		_, changed := s.Live()
		if name == "undo" {
			update(t, s, setTime(7100))
			_, changed = s.Live()
		}
		do()
		select {
		case <-changed:
		default:
			t.Errorf("%s: no signal", name)
		}
	}
}
