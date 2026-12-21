package app

import (
	"fmt"
	"strings"
	"time"
)

const dateLayout = "2006-01-02"

func parseDateRange(dateRange string) (time.Time, time.Time, error) {
	parts := strings.Split(dateRange, "..")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return time.Time{}, time.Time{}, fmt.Errorf("date-range must be yyyy-MM-dd..yyyy-MM-dd")
	}

	from, err := time.Parse(dateLayout, parts[0])
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("parse date-range start: %w", err)
	}
	to, err := time.Parse(dateLayout, parts[1])
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("parse date-range end: %w", err)
	}
	if from.After(to) {
		return time.Time{}, time.Time{}, fmt.Errorf("date-range start %s is after end %s", parts[0], parts[1])
	}
	return from, to, nil
}

// previousRange is the window of the same length that ends the day before from.
func previousRange(from, to time.Time) (time.Time, time.Time) {
	days := int(to.Sub(from).Hours()/24) + 1
	prevTo := from.AddDate(0, 0, -1)
	prevFrom := prevTo.AddDate(0, 0, -(days - 1))
	return prevFrom, prevTo
}

func pullRequestQuery(org, user string, exclude []string) string {
	query := fmt.Sprintf("is:pr archived:false org:%s", org)
	for _, login := range exclude {
		login = strings.TrimSpace(login)
		if login == "" {
			continue
		}
		query += " -author:" + login
	}
	if user != "" {
		query += " author:" + user
	}
	return query
}

// inDateRange reports whether t falls on a UTC day from start through end, inclusive.
func inDateRange(t, from, to time.Time) bool {
	if t.IsZero() {
		return false
	}
	day := time.Date(t.UTC().Year(), t.UTC().Month(), t.UTC().Day(), 0, 0, 0, 0, time.UTC)
	return !day.Before(from) && !day.After(to)
}

func excluded(login string, list []string) bool {
	for _, item := range list {
		if strings.EqualFold(login, strings.TrimSpace(item)) {
			return true
		}
	}
	return false
}
