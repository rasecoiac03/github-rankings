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

// eachDay returns every calendar day from from through to, inclusive.
func eachDay(from, to time.Time) []string {
	days := make([]string, 0)
	for !from.After(to) {
		days = append(days, from.Format(dateLayout))
		from = from.Add(24 * time.Hour)
	}
	return days
}

func pullRequestQuery(org, user, dateQuery string) string {
	query := fmt.Sprintf("NOT Snyk is:pr archived:false org:%s", org)
	if dateQuery != "" {
		query += " created:" + dateQuery
	}
	if user != "" {
		query += " author:" + user
	}
	return query
}
