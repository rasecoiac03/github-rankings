package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"

	"github.com/rasecoiac03/github-rankings/internal/rank"
)

// LoadReport is the review-load report written to stdout or a file.
type LoadReport struct {
	Opened         int
	Reviewed       int
	Waiting        int
	MedianHours    float64
	P90Hours       float64
	TopTwoShare    float64
	FirstReviewers []rank.Entry
}

// WriteLoad renders a review-load report. CSV is only the first-reviewer table.
func WriteLoad(w io.Writer, format string, report LoadReport) error {
	switch format {
	case "", "markdown":
		_, err := fmt.Fprint(w, loadMarkdown(report))
		return err
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(loadJSON(report))
	case "csv":
		out := csv.NewWriter(w)
		if err := out.Write([]string{"user", "count"}); err != nil {
			return err
		}
		for _, entry := range report.FirstReviewers {
			if err := out.Write([]string{entry.Name, strconv.Itoa(entry.Count)}); err != nil {
				return err
			}
		}
		out.Flush()
		return out.Error()
	default:
		return fmt.Errorf("unknown format %q (want markdown, json, or csv)", format)
	}
}

func loadMarkdown(report LoadReport) string {
	text := fmt.Sprintf("pull requests opened: %d\nwith a first review: %d\nstill waiting: %d\n\nmedian wait: %s hours\np90 wait: %s hours\ntop two reviewers: %s%%\n\n",
		report.Opened, report.Reviewed, report.Waiting,
		formatHours(report.MedianHours), formatHours(report.P90Hours), formatShare(report.TopTwoShare))
	return text + Markdown("user", report.FirstReviewers) + "\n"
}

func formatHours(hours float64) string {
	return strconv.FormatFloat(hours, 'f', 1, 64)
}

func formatShare(share float64) string {
	return strconv.FormatFloat(share*100, 'f', 1, 64)
}

type loadPayload struct {
	Opened         int     `json:"opened"`
	Reviewed       int     `json:"reviewed"`
	Waiting        int     `json:"waiting"`
	MedianHours    float64 `json:"median_hours"`
	P90Hours       float64 `json:"p90_hours"`
	TopTwoShare    float64 `json:"top_two_share"`
	FirstReviewers []row   `json:"first_reviewers"`
}

func loadJSON(report LoadReport) loadPayload {
	reviewers := make([]row, len(report.FirstReviewers))
	for i, entry := range report.FirstReviewers {
		reviewers[i] = row{Name: entry.Name, Count: entry.Count}
	}
	return loadPayload{
		Opened:         report.Opened,
		Reviewed:       report.Reviewed,
		Waiting:        report.Waiting,
		MedianHours:    report.MedianHours,
		P90Hours:       report.P90Hours,
		TopTwoShare:    report.TopTwoShare,
		FirstReviewers: reviewers,
	}
}
