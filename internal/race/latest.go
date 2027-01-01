package race

// RunRef points to a run. Racer and Run count from zero.
type RunRef struct {
	TeamID string `json:"teamId"`
	Racer  int    `json:"racer"`
	Run    int    `json:"run"`
}

// Renumber sets Seq on every run by comparing with the previous version of the
// race: runs that were already entered keep their number, new ones follow.
func (r *Race) Renumber(prev Race) {
	type key struct {
		team       string
		racer, run int
	}
	old, last := map[key]Run{}, int64(0)
	for _, t := range prev.Teams {
		for i, p := range t.Racers {
			for k, run := range p.Runs {
				old[key{t.ID, i, k}] = run
				last = max(last, run.Seq)
			}
		}
	}
	for _, t := range r.Teams {
		for i, p := range t.Racers {
			for k := range p.Runs {
				run := &p.Runs[k]
				switch before := old[key{t.ID, i, k}]; {
				case run.Status == StatusOpen:
					run.Seq = 0
				case before.Status != StatusOpen:
					run.Seq = before.Seq
				default:
					last++
					run.Seq = last
				}
			}
		}
	}
}

// Latest returns the most recently entered run with a time, or nil.
func (r Race) Latest() *RunRef {
	var best *RunRef
	var seq int64
	for _, t := range r.Teams {
		for i, p := range t.Racers[:min(len(t.Racers), r.RacersPerTeam)] {
			for k, run := range p.Runs[:min(len(p.Runs), r.RunsPerRacer)] {
				if run.Status == StatusOK && run.Seq > seq {
					best, seq = &RunRef{t.ID, i, k}, run.Seq
				}
			}
		}
	}
	return best
}
