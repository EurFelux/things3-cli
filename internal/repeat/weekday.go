package repeat

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

var weekdayTokens = map[string]time.Weekday{
	"sun": time.Sunday, "sunday": time.Sunday,
	"mon": time.Monday, "monday": time.Monday,
	"tue": time.Tuesday, "tuesday": time.Tuesday,
	"wed": time.Wednesday, "wednesday": time.Wednesday,
	"thu": time.Thursday, "thursday": time.Thursday,
	"fri": time.Friday, "friday": time.Friday,
	"sat": time.Saturday, "saturday": time.Saturday,
}

// ParseWeekdays parses weekday tokens — abbreviations (mon..sun), full names
// (monday..sunday), or the aliases "weekdays" (Mon–Fri) and "weekends"
// (Sat,Sun) — into a de-duplicated slice sorted ascending by time.Weekday.
func ParseWeekdays(tokens []string) ([]time.Weekday, error) {
	set := map[time.Weekday]bool{}
	for _, raw := range tokens {
		token := strings.ToLower(strings.TrimSpace(raw))
		if token == "" {
			continue
		}
		switch token {
		case "weekdays":
			for _, d := range []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday} {
				set[d] = true
			}
		case "weekends":
			set[time.Saturday] = true
			set[time.Sunday] = true
		default:
			d, ok := weekdayTokens[token]
			if !ok {
				return nil, fmt.Errorf("invalid weekday %q (use mon..sun, weekdays, or weekends)", raw)
			}
			set[d] = true
		}
	}
	if len(set) == 0 {
		return nil, fmt.Errorf("no weekdays provided")
	}
	days := make([]time.Weekday, 0, len(set))
	for d := range set {
		days = append(days, d)
	}
	sort.Slice(days, func(i, j int) bool { return days[i] < days[j] })
	return days, nil
}
