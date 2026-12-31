// Command demo prints fixture output in the same formats as the CLI.
// The names and counts are illustrative. This is not a live GitHub query.
package main

import (
	"fmt"
	"os"

	"github.com/rasecoiac03/github-rankings/internal/output"
	"github.com/rasecoiac03/github-rankings/internal/rank"
)

func main() {
	entries := []rank.Entry{
		{Name: "amy", Count: 12},
		{Name: "bob", Count: 4},
	}
	fmt.Println("Illustrative fixture, not a live GitHub query.")
	fmt.Println()
	if err := output.Write(os.Stdout, "markdown", "user", entries); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println()
	if err := output.Write(os.Stdout, "json", "user", entries); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := output.Write(os.Stdout, "csv", "user", entries); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println()
	report := output.LoadReport{
		Opened:      18,
		Reviewed:    15,
		Waiting:     3,
		MedianHours: 6.5,
		P90Hours:    28,
		TopTwoShare: 0.6,
		FirstReviewers: []rank.Entry{
			{Name: "cara", Count: 9},
			{Name: "dee", Count: 6},
		},
	}
	if err := output.WriteLoad(os.Stdout, "markdown", report); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
