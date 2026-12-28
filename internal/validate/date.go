package validate

import (
	"fmt"
	"regexp"
	"time"
)

var lastMonthsView = regexp.MustCompile(`^last_[1-9][0-9]*_months$`)

// IsLastMonthsView reports whether view is last_N_months with a positive N.
func IsLastMonthsView(view string) bool {
	return lastMonthsView.MatchString(view)
}

// Date validates a calendar date in YYYY-MM-DD format.
func Date(field, date string) error {
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return fmt.Errorf("invalid %s %q: must be a valid YYYY-MM-DD date", field, date)
	}
	return nil
}

// Year validates a four-digit year.
func Year(year int) error {
	if year < 1000 || year > 9999 {
		return fmt.Errorf("invalid year %d: must be a four-digit year", year)
	}
	return nil
}
