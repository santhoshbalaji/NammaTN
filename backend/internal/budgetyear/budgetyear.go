// Package budgetyear names Tamil Nadu's fiscal years ("2026-27": 1 April
// 2026 to 31 March 2027) and decides which one the budget pages show when a
// request names none.
//
// The rule (see docs/budget-rollover-plan.md): the current year is the newest
// published year whose 1 April has passed in India. A budget presented in
// February therefore stays one click away (?year=) until its year starts, and
// the default moves on 1 April with no deploy. With nothing published, the
// running financial year is used.
package budgetyear

import (
	"fmt"
	"strconv"
	"time"
)

// ist is India Standard Time (no daylight saving), where the fiscal year
// turns over at midnight on 1 April.
var ist = time.FixedZone("IST", 5*3600+1800)

// Parse returns the starting calendar year of a fiscal year written "YYYY-YY"
// (the second part is the next year's last two digits).
func Parse(fy string) (int, error) {
	if len(fy) != 7 || fy[4] != '-' {
		return 0, fmt.Errorf("budgetyear: %q is not YYYY-YY", fy)
	}
	start, err := strconv.Atoi(fy[:4])
	if err != nil || start < 1900 {
		return 0, fmt.Errorf("budgetyear: %q is not YYYY-YY", fy)
	}
	end, err := strconv.Atoi(fy[5:])
	if err != nil || end != (start+1)%100 {
		return 0, fmt.Errorf("budgetyear: %q does not end the year after it starts", fy)
	}
	return start, nil
}

// Format writes the fiscal year that starts in the given calendar year.
func Format(start int) string {
	return fmt.Sprintf("%d-%02d", start, (start+1)%100)
}

// Valid reports whether fy is a well-formed fiscal year.
func Valid(fy string) bool {
	_, err := Parse(fy)
	return err == nil
}

// Previous returns the fiscal year before fy.
func Previous(fy string) (string, error) {
	start, err := Parse(fy)
	if err != nil {
		return "", err
	}
	return Format(start - 1), nil
}

// Running returns the fiscal year in progress at now, in India.
func Running(now time.Time) string {
	t := now.In(ist)
	start := t.Year()
	if t.Month() < time.April {
		start--
	}
	return Format(start)
}

// Current returns the year the budget pages show by default: the newest of
// the published years that has started by now, else the running year.
// Malformed entries in published are ignored.
func Current(now time.Time, published []string) string {
	running, _ := Parse(Running(now))
	best := -1
	for _, fy := range published {
		start, err := Parse(fy)
		if err != nil || start > running {
			continue
		}
		if start > best {
			best = start
		}
	}
	if best < 0 {
		return Format(running)
	}
	return Format(best)
}

// Upcoming returns the published years that have not started yet (a budget
// presented before its 1 April), oldest first.
func Upcoming(now time.Time, published []string) []string {
	running, _ := Parse(Running(now))
	var starts []int
	seen := map[int]bool{}
	for _, fy := range published {
		start, err := Parse(fy)
		if err != nil || start <= running || seen[start] {
			continue
		}
		seen[start] = true
		starts = append(starts, start)
	}
	for i := 1; i < len(starts); i++ {
		for j := i; j > 0 && starts[j] < starts[j-1]; j-- {
			starts[j], starts[j-1] = starts[j-1], starts[j]
		}
	}
	out := make([]string, len(starts))
	for i, s := range starts {
		out[i] = Format(s)
	}
	return out
}
