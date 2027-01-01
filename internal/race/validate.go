package race

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Limits keep imported files and typos within a range the screens can show.
const (
	MaxTeams  = 30
	MaxRacers = 20
	MaxRuns   = 10
	maxName   = 80
	maxTime   = Time(60 * 60 * 100)
)

var (
	idPattern    = regexp.MustCompile(`^[a-z0-9]{1,32}$`)
	colorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

// Normalize trims names, fills in defaults and pads every team to the
// configured number of racers and runs. Surplus racers and runs stay in the
// data, so lowering a number by mistake loses nothing. It then checks the race
// and returns a German message for the coordinator if something is wrong.
func (r *Race) Normalize() error {
	if !idPattern.MatchString(r.ID) {
		return fmt.Errorf("Das Rennen hat keine gültige Kennung.")
	}
	if err := cleanName(&r.Name, "Der Name des Rennens"); err != nil {
		return err
	}
	if r.Name == "" {
		return fmt.Errorf("Das Rennen braucht einen Namen.")
	}
	switch r.Sky {
	case "":
		r.Sky = SkyDay
	case SkyDay, SkyNight:
	default:
		return fmt.Errorf("Unbekannte Darstellung %q.", r.Sky)
	}
	switch r.MissingRule {
	case "":
		r.MissingRule = MissingExclude
	case MissingExclude, MissingPenalty, MissingUnranked:
	default:
		return fmt.Errorf("Unbekannte Regel für fehlende Läufe %q.", r.MissingRule)
	}
	if r.RacersPerTeam < 1 || r.RacersPerTeam > MaxRacers {
		return fmt.Errorf("Es sind 1 bis %d Starter pro Team möglich.", MaxRacers)
	}
	if r.RunsPerRacer < 1 || r.RunsPerRacer > MaxRuns {
		return fmt.Errorf("Es sind 1 bis %d Läufe pro Starter möglich.", MaxRuns)
	}
	if r.PenaltyTime < 0 || r.PenaltyTime > maxTime {
		return fmt.Errorf("Die Strafzeit ist ungültig.")
	}
	if r.MissingRule == MissingPenalty && r.PenaltyTime == 0 {
		return fmt.Errorf("Bitte eine Strafzeit eingeben.")
	}
	if len(r.Teams) > MaxTeams {
		return fmt.Errorf("Es sind höchstens %d Teams möglich.", MaxTeams)
	}
	if r.Teams == nil {
		r.Teams = []Team{}
	}
	seen := map[string]bool{}
	for i := range r.Teams {
		t := &r.Teams[i]
		if !idPattern.MatchString(t.ID) || seen[t.ID] {
			return fmt.Errorf("Team %d hat keine eindeutige Kennung.", i+1)
		}
		seen[t.ID] = true
		if err := t.normalize(i, r.RacersPerTeam, r.RunsPerRacer); err != nil {
			return err
		}
	}
	return nil
}

func (t *Team) normalize(index, racers, runs int) error {
	if err := cleanName(&t.Name, fmt.Sprintf("Der Name von Team %d", index+1)); err != nil {
		return err
	}
	if t.Name == "" {
		t.Name = fmt.Sprintf("Team %d", index+1)
	}
	if !colorPattern.MatchString(t.Color) {
		return fmt.Errorf("%s hat keine gültige Farbe.", t.Name)
	}
	if len(t.Racers) > MaxRacers {
		return fmt.Errorf("%s hat zu viele Starter.", t.Name)
	}
	for len(t.Racers) < racers {
		t.Racers = append(t.Racers, Racer{})
	}
	for i := range t.Racers {
		p := &t.Racers[i]
		if err := cleanName(&p.Name, fmt.Sprintf("Der Name von Starter %d in %s", i+1, t.Name)); err != nil {
			return err
		}
		if len(p.Runs) > MaxRuns {
			return fmt.Errorf("Starter %d in %s hat zu viele Läufe.", i+1, t.Name)
		}
		for len(p.Runs) < runs {
			p.Runs = append(p.Runs, Run{})
		}
		for k := range p.Runs {
			run := &p.Runs[k]
			if run.Status == StatusOpen || run.Seq < 0 {
				run.Seq = 0
			}
			switch run.Status {
			case StatusOK:
				if run.Time <= 0 || run.Time > maxTime {
					return fmt.Errorf("Starter %d in %s hat in Lauf %d keine gültige Zeit.", i+1, t.Name, k+1)
				}
			case StatusOpen, StatusDNS, StatusDNF, StatusDSQ:
				run.Time = 0
			default:
				return fmt.Errorf("Starter %d in %s hat in Lauf %d einen unbekannten Status.", i+1, t.Name, k+1)
			}
		}
	}
	return nil
}

func cleanName(s *string, what string) error {
	*s = strings.TrimSpace(*s)
	if utf8.RuneCountInString(*s) > maxName {
		return fmt.Errorf("%s ist zu lang (höchstens %d Zeichen).", what, maxName)
	}
	return nil
}
