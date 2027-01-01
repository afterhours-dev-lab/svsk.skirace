// Package race holds the race data and the scoring rules.
package race

// RunStatus is the state of a single run.
type RunStatus string

const (
	StatusOpen RunStatus = ""    // not entered yet
	StatusOK   RunStatus = "ok"  // finished with a time
	StatusDNS  RunStatus = "dns" // did not start
	StatusDNF  RunStatus = "dnf" // did not finish
	StatusDSQ  RunStatus = "dsq" // disqualified
)

// MissingRule decides how runs without a valid time (DNS, DNF, DSQ) count.
type MissingRule string

const (
	MissingExclude  MissingRule = "exclude"  // leave the run out of the team average
	MissingPenalty  MissingRule = "penalty"  // count the run with Race.PenaltyTime
	MissingUnranked MissingRule = "unranked" // take the whole team out of the scoring
)

// Sky selects the look of the live view.
type Sky string

const (
	SkyDay   Sky = "day"
	SkyNight Sky = "night"
)

// Run is one timed descent.
type Run struct {
	Status RunStatus `json:"status"`
	Time   Time      `json:"time"` // only meaningful for StatusOK
	// Seq orders runs by when they were entered. Correcting a run keeps it.
	Seq int64 `json:"seq,omitempty"`
}

// Racer is a team member. The position in Team.Racers is the starter number.
type Racer struct {
	Name string `json:"name"`
	Runs []Run  `json:"runs"`
}

// Team is a group of racers scored together.
type Team struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Color  string  `json:"color"`
	Racers []Racer `json:"racers"`
}

// Race is a complete race with its settings.
type Race struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Sky           Sky         `json:"sky"`
	RacersPerTeam int         `json:"racersPerTeam"`
	RunsPerRacer  int         `json:"runsPerRacer"`
	MissingRule   MissingRule `json:"missingRule"` // empty means MissingExclude
	PenaltyTime   Time        `json:"penaltyTime"`
	Teams         []Team      `json:"teams"`
}
