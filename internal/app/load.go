package app

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"math"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/rasecoiac03/github-rankings/internal/gh"
	"github.com/rasecoiac03/github-rankings/internal/rank"
	"golang.org/x/sync/errgroup"
)

// loadProgress receives "load done/total" lines on stderr.
var loadProgress io.Writer = os.Stderr

// LoadOptions selects the pull requests whose first review is measured.
type LoadOptions struct {
	Org       string
	DateRange string
	Exclude   []string
}

// LoadReport is how long pull requests opened in the range waited for a first review.
type LoadReport struct {
	Opened         int
	Reviewed       int
	Waiting        int
	MedianHours    float64
	P90Hours       float64
	TopTwoShare    float64
	FirstReviewers []rank.Entry
}

// Load measures time to first review for pull requests opened in the date range.
func Load(ctx context.Context, client gh.Client, opts LoadOptions) (LoadReport, error) {
	from, to, err := parseDateRange(opts.DateRange)
	if err != nil {
		return LoadReport{}, err
	}
	query := pullRequestQuery(opts.Org, "", opts.Exclude)
	slog.Debug("search opened pull requests", "query", query, "from", from.Format(dateLayout), "to", to.Format(dateLayout))
	issues, err := client.SearchCreatedRange(ctx, query, from, to)
	if err != nil {
		return LoadReport{}, err
	}

	var jobs []gh.Issue
	for _, issue := range issues {
		if issue.Repo == "" || issue.Number == 0 {
			continue
		}
		jobs = append(jobs, issue)
	}

	type result struct {
		reviewer string
		wait     time.Duration
		reviewed bool
		skipped  bool
	}
	results := make([]result, len(jobs))

	var mu sync.Mutex
	done := 0
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(reviewWorkers)
	for i, issue := range jobs {
		i, issue := i, issue
		group.Go(func() error {
			reviews, err := client.ListReviews(ctx, opts.Org, issue.Repo, issue.Number)
			if gh.IsNotFound(err) {
				slog.Warn("skipping missing pull request", "pr", fmt.Sprintf("%s/%s#%d", opts.Org, issue.Repo, issue.Number))
				results[i] = result{skipped: true}
				err = nil
			}
			mu.Lock()
			done++
			_, _ = fmt.Fprintf(loadProgress, "load %d/%d\n", done, len(jobs))
			mu.Unlock()
			if err != nil {
				return err
			}
			if results[i].skipped {
				return nil
			}
			review, ok := firstReview(issue, reviews, opts.Exclude)
			if !ok {
				return nil
			}
			wait := review.SubmittedAt.Sub(issue.CreatedAt)
			if wait < 0 {
				wait = 0
			}
			results[i] = result{reviewer: review.Author, wait: wait, reviewed: true}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return LoadReport{}, err
	}

	report := LoadReport{}
	counts := map[string]int{}
	var waits []float64
	for _, item := range results {
		if item.skipped {
			continue
		}
		report.Opened++
		if !item.reviewed {
			report.Waiting++
			continue
		}
		report.Reviewed++
		counts[item.reviewer]++
		waits = append(waits, item.wait.Hours())
	}
	report.MedianHours = median(waits)
	report.P90Hours = percentile90(waits)
	report.FirstReviewers = rank.FromCounts(counts)
	report.TopTwoShare = topTwoShare(report.FirstReviewers, report.Reviewed)
	return report, nil
}

// LoadCompare is the load report for the range and for the window just before it.
type LoadCompare struct {
	Current  LoadReport
	Previous LoadReport
	PrevFrom string
	PrevTo   string
}

// CompareLoad measures the range and the previous window of the same length.
func CompareLoad(ctx context.Context, client gh.Client, opts LoadOptions) (LoadCompare, error) {
	current, err := Load(ctx, client, opts)
	if err != nil {
		return LoadCompare{}, err
	}
	from, to, err := parseDateRange(opts.DateRange)
	if err != nil {
		return LoadCompare{}, err
	}
	prevFrom, prevTo := previousRange(from, to)
	prevOpts := opts
	prevOpts.DateRange = prevFrom.Format(dateLayout) + ".." + prevTo.Format(dateLayout)
	previous, err := Load(ctx, client, prevOpts)
	if err != nil {
		return LoadCompare{}, err
	}
	return LoadCompare{
		Current:  current,
		Previous: previous,
		PrevFrom: prevFrom.Format(dateLayout),
		PrevTo:   prevTo.Format(dateLayout),
	}, nil
}

func firstReview(issue gh.Issue, reviews []gh.Review, exclude []string) (gh.Review, bool) {
	var best gh.Review
	found := false
	for _, review := range reviews {
		if review.Author == "" || review.SubmittedAt.IsZero() {
			continue
		}
		switch strings.ToUpper(review.State) {
		case "APPROVED", "CHANGES_REQUESTED", "COMMENTED":
		default:
			continue
		}
		if strings.EqualFold(review.Author, issue.Author) || excluded(review.Author, exclude) {
			continue
		}
		if !found || review.SubmittedAt.Before(best.SubmittedAt) {
			best = review
			found = true
		}
	}
	return best, found
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid]
	}
	return (sorted[mid-1] + sorted[mid]) / 2
}

func percentile90(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	index := int(math.Ceil(0.9*float64(len(sorted)))) - 1
	if index < 0 {
		index = 0
	}
	if index >= len(sorted) {
		index = len(sorted) - 1
	}
	return sorted[index]
}

func topTwoShare(entries []rank.Entry, reviewed int) float64 {
	if reviewed == 0 {
		return 0
	}
	n := 0
	for i, entry := range entries {
		if i == 2 {
			break
		}
		n += entry.Count
	}
	return float64(n) / float64(reviewed)
}
