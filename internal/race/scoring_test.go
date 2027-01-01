package race

import (
	"math"
	"testing"
)

// team builds a team with one run per racer. Zero means open, negative means DNF.
func team(id string, times ...Time) Team {
	t := Team{ID: id}
	for _, x := range times {
		run := Run{Status: StatusOK, Time: x}
		if x == 0 {
			run = Run{}
		} else if x < 0 {
			run = Run{Status: StatusDNF}
		}
		t.Racers = append(t.Racers, Racer{Runs: []Run{run}})
	}
	return t
}

func newRace(rule MissingRule, teams ...Team) Race {
	return Race{RacersPerTeam: 2, RunsPerRacer: 1, MissingRule: rule, PenaltyTime: 9000, Teams: teams}
}

func check(t *testing.T, s Standings, average float64, want ...Entry) {
	t.Helper()
	if math.Abs(s.Average-average) > 1e-9 {
		t.Errorf("average = %v, want %v", s.Average, average)
	}
	if len(s.Entries) != len(want) {
		t.Fatalf("got %d entries, want %d", len(s.Entries), len(want))
	}
	for i, w := range want {
		g := s.Entries[i]
		if g.TeamID != w.TeamID || g.Rank != w.Rank || math.Abs(g.Difference-w.Difference) > 1e-9 {
			t.Errorf("entry %d = %s rank %d diff %v, want %s rank %d diff %v",
				i, g.TeamID, g.Rank, g.Difference, w.TeamID, w.Rank, w.Difference)
		}
	}
}

func TestClosestToAverageWins(t *testing.T) {
	s := Score(newRace("",
		team("adler", 7000, 7040), team("gams", 7150, 7230),
		team("steinbock", 7240, 7240), team("fuchs", 7400, 7500)))
	check(t, s, 7225,
		Entry{TeamID: "steinbock", Rank: 1, Difference: 15}, Entry{TeamID: "gams", Rank: 2, Difference: -35},
		Entry{TeamID: "adler", Rank: 3, Difference: -205}, Entry{TeamID: "fuchs", Rank: 4, Difference: 225})
	if !s.Complete || s.RunsEntered != 8 || s.Entries[1].Spread != 80 {
		t.Errorf("unexpected standings: %+v", s)
	}
}

func TestTiesShareRank(t *testing.T) {
	s := Score(newRace("", team("a", 7000, 7000), team("b", 7200, 7200), team("c", 7100, 7101), team("d", 7100, 7099)))
	check(t, s, 7100,
		Entry{TeamID: "c", Rank: 1, Difference: .5}, Entry{TeamID: "d", Rank: 1, Difference: -.5},
		Entry{TeamID: "a", Rank: 3, Difference: -100}, Entry{TeamID: "b", Rank: 3, Difference: 100})
}

func TestTwoTeamsAlwaysTie(t *testing.T) {
	// Thirds cannot be represented as floats, so this also covers exactness.
	r := newRace("", team("a", 7000, 7001, 7001), team("b", 7333, 7411, 7502))
	r.RacersPerTeam = 3
	for _, e := range Score(r).Entries {
		if e.Rank != 1 {
			t.Errorf("%s has rank %d, want 1", e.TeamID, e.Rank)
		}
	}
}

func TestTeamsCountEquallyWithOpenRuns(t *testing.T) {
	s := Score(newRace("", team("a", 7000, 0), team("b", 7200, 7200), team("c", 7400, 7600), team("d", 0, 0)))
	check(t, s, 21700.0/3,
		Entry{TeamID: "b", Rank: 1, Difference: 7200 - 21700.0/3}, Entry{TeamID: "a", Rank: 2, Difference: 7000 - 21700.0/3},
		Entry{TeamID: "c", Rank: 3, Difference: 7500 - 21700.0/3}, Entry{TeamID: "d"})
	if s.Complete || s.RunsEntered != 5 || s.RunsTotal != 8 {
		t.Errorf("progress = %d/%d, complete %v", s.RunsEntered, s.RunsTotal, s.Complete)
	}
}

func TestMissingRules(t *testing.T) {
	teams := []Team{team("a", 7000, -1), team("b", 7100, 7100), team("c", 7300, 7300)}
	check(t, Score(newRace(MissingExclude, teams...)), 21400.0/3,
		Entry{TeamID: "b", Rank: 1, Difference: 7100 - 21400.0/3}, Entry{TeamID: "a", Rank: 2, Difference: 7000 - 21400.0/3},
		Entry{TeamID: "c", Rank: 3, Difference: 7300 - 21400.0/3})
	check(t, Score(newRace(MissingPenalty, teams...)), 22400.0/3,
		Entry{TeamID: "c", Rank: 1, Difference: 7300 - 22400.0/3}, Entry{TeamID: "b", Rank: 2, Difference: 7100 - 22400.0/3},
		Entry{TeamID: "a", Rank: 3, Difference: 8000 - 22400.0/3})
	s := Score(newRace(MissingUnranked, teams...))
	check(t, s, 7200,
		Entry{TeamID: "b", Rank: 1, Difference: -100}, Entry{TeamID: "c", Rank: 1, Difference: 100},
		Entry{TeamID: "a", Rank: 0, Difference: -200})
	if !s.Complete {
		t.Error("a missing run still counts as entered")
	}
}

func TestNoRanksBeforeThirdTeam(t *testing.T) {
	times := []Time{7000, 7300, 7100, 7200}
	for n := range 5 {
		r := newRace("")
		for i, x := range times {
			if i >= n {
				x = 0
			}
			r.Teams = append(r.Teams, team(string(rune('a'+i)), x, 0))
		}
		s := Score(r)
		if want := n >= 3; s.Ranked != want || (s.Entries[0].Rank == 1) != want {
			t.Errorf("%d teams with a time: ranked %v, first rank %d", n, s.Ranked, s.Entries[0].Rank)
		}
	}
	// A finished race is always ranked, even if only one team has a time.
	if s := Score(newRace("", team("a", 7000, 7000), team("b", -1, -1), team("c", -1, -1))); !s.Ranked {
		t.Error("finished race is not ranked")
	}
}

func TestEmptyRace(t *testing.T) {
	if s := Score(Race{}); s.HasAverage || s.Complete || len(s.Entries) != 0 {
		t.Errorf("unexpected standings: %+v", s)
	}
}
