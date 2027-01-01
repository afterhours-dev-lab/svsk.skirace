package race

import "testing"

func TestLatest(t *testing.T) {
	step := func(prev Race, a, b Time) Race {
		r := newRace("", team("a", a), team("b", b))
		r.Renumber(prev)
		return r
	}
	want := func(r Race, id string) {
		t.Helper()
		if l := r.Latest(); (l == nil) != (id == "") || (l != nil && l.TeamID != id) {
			t.Errorf("latest = %+v, want %q", l, id)
		}
	}
	r := step(Race{}, 0, 0)
	want(r, "")
	r = step(r, 0, 7000)
	want(r, "b")
	r = step(r, 7100, 7000)
	want(r, "a")
	r = step(r, 7100, 7050) // a correction is not news
	want(r, "a")
	want(step(r, 0, 7050), "b")  // a cleared run gives way to the one before
	want(step(r, -1, 7050), "b") // a run without a time is not shown
}
