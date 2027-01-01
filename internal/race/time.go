package race

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Time is a duration in hundredths of a second.
type Time int64

// ErrInvalidTime is returned by ParseTime for input it cannot read.
var ErrInvalidTime = errors.New("invalid time")

var (
	digitsOnly = regexp.MustCompile(`^\d{3,6}$`)
	separated  = regexp.MustCompile(`^(?:(\d{1,2}):)?(\d{1,3})(?:[.,](\d{1,2}))?$`)
)

// String formats the time the German way, for example 1:12,34.
func (t Time) String() string {
	sign := ""
	if t < 0 {
		sign, t = "-", -t
	}
	return fmt.Sprintf("%s%d:%02d,%02d", sign, t/6000, t/100%60, t%100)
}

// ParseTime reads 1:12,34 and 72,34 as well as plain digits such as 11234,
// where the last four digits are seconds and hundredths. Seconds above 59 are
// accepted only without minutes.
func ParseTime(s string) (Time, error) {
	s = strings.TrimSpace(s)
	var min, sec, hun string
	if digitsOnly.MatchString(s) {
		hun, s = s[len(s)-2:], s[:len(s)-2]
		cut := max(0, len(s)-2)
		min, sec = s[:cut], s[cut:]
	} else if m := separated.FindStringSubmatch(s); m != nil && (m[1] != "" || m[3] != "") {
		min, sec, hun = m[1], m[2], m[3]
		if len(hun) == 1 {
			hun += "0"
		}
	} else {
		return 0, fmt.Errorf("%w: %q", ErrInvalidTime, s)
	}
	// The patterns above allow digits only, so an empty part is the only
	// possible error and counts as zero.
	m, _ := strconv.Atoi(min)
	c, _ := strconv.Atoi(sec)
	h, _ := strconv.Atoi(hun)
	t := Time(m*6000 + c*100 + h)
	if (min != "" && c > 59) || t == 0 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidTime, s)
	}
	return t, nil
}
