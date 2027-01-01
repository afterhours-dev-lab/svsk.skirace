package race

import (
	"math/big"
	"slices"
)

// Entry is one team's line in the standings. Average, Difference and Spread
// are in hundredths of a second and meaningful only when HasAverage is set.
type Entry struct {
	TeamID      string  `json:"teamId"`
	Rank        int     `json:"rank"` // 0 when the team is not ranked
	HasAverage  bool    `json:"hasAverage"`
	Average     float64 `json:"average"`
	Difference  float64 `json:"difference"` // negative: faster than the overall average
	Spread      Time    `json:"spread"`     // slowest minus fastest valid time
	RunsEntered int     `json:"runsEntered"`
}

// Standings is the current state of a race.
type Standings struct {
	HasAverage  bool    `json:"hasAverage"`
	Average     float64 `json:"average"` // mean of the scored teams' averages
	RunsEntered int     `json:"runsEntered"`
	RunsTotal   int     `json:"runsTotal"`
	Complete    bool    `json:"complete"`
	// Ranked reports whether ranks are given yet. One team always matches the
	// average and two are always equally far from it, so ranking starts with
	// the third team that has a time.
	Ranked  bool    `json:"ranked"`
	Entries []Entry `json:"entries"` // ranked teams first, then the others in team order
}

const minRanked = 3

// Score computes the standings. Averages are compared as exact fractions, so
// teams share a rank only on a true tie, never because of rounding.
func Score(r Race) Standings {
	type scored struct {
		entry     Entry
		avg, dist *big.Rat // avg is nil without counted runs, dist is nil unless ranked
	}
	s := Standings{RunsTotal: len(r.Teams) * r.RacersPerTeam * r.RunsPerRacer}
	teams := make([]scored, len(r.Teams))
	sum, count, candidates := new(big.Rat), int64(0), int64(0)

	for i, t := range r.Teams {
		total, n, entered, out, spread := tally(t, r)
		s.RunsEntered += entered
		teams[i].entry = Entry{TeamID: t.ID, RunsEntered: entered, Spread: spread}
		if !out {
			candidates++
		}
		if n == 0 {
			continue
		}
		avg := big.NewRat(total, n)
		teams[i].avg = avg
		teams[i].entry.HasAverage = true
		teams[i].entry.Average, _ = avg.Float64()
		if !out {
			teams[i].dist = new(big.Rat)
			sum.Add(sum, avg)
			count++
		}
	}
	s.Complete = s.RunsTotal > 0 && s.RunsEntered >= s.RunsTotal

	s.Ranked = count > 0 && (s.Complete || count >= min(minRanked, candidates))

	if count > 0 {
		overall := sum.Quo(sum, big.NewRat(count, 1))
		s.HasAverage = true
		s.Average, _ = overall.Float64()
		for i := range teams {
			t := &teams[i]
			if t.avg == nil {
				continue
			}
			diff := new(big.Rat).Sub(t.avg, overall)
			t.entry.Difference, _ = diff.Float64()
			if t.dist != nil {
				t.dist.Abs(diff)
			}
		}
	}

	slices.SortStableFunc(teams, func(a, b scored) int {
		switch {
		case a.dist != nil && b.dist != nil:
			return a.dist.Cmp(b.dist)
		case a.dist != nil:
			return -1
		case b.dist != nil:
			return 1
		}
		return 0
	})
	for i := range teams {
		t := &teams[i]
		if t.dist != nil && s.Ranked {
			t.entry.Rank = i + 1
			if i > 0 && t.dist.Cmp(teams[i-1].dist) == 0 {
				t.entry.Rank = teams[i-1].entry.Rank
			}
		}
		s.Entries = append(s.Entries, t.entry)
	}
	return s
}

// tally adds up the counted runs of a team. Runs beyond the configured number
// of racers and runs are ignored. out reports that the team is not scored.
func tally(t Team, r Race) (total, n int64, entered int, out bool, spread Time) {
	var fastest, slowest Time
	for _, racer := range t.Racers[:min(len(t.Racers), r.RacersPerTeam)] {
		for _, run := range racer.Runs[:min(len(racer.Runs), r.RunsPerRacer)] {
			switch run.Status {
			case StatusOpen:
				continue
			case StatusOK:
				total += int64(run.Time)
				n++
				if fastest == 0 || run.Time < fastest {
					fastest = run.Time
				}
				slowest = max(slowest, run.Time)
			default:
				switch r.MissingRule {
				case MissingPenalty:
					total += int64(r.PenaltyTime)
					n++
				case MissingUnranked:
					out = true
				}
			}
			entered++
		}
	}
	return total, n, entered, out, slowest - fastest
}
