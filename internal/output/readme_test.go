package output

import (
	"os"
	"strings"
	"testing"

	"github.com/rasecoiac03/github-rankings/internal/rank"
)

func TestREADMEExampleMatchesFixture(t *testing.T) {
	example := Markdown("user", []rank.Entry{
		{Name: "amy", Count: 12},
		{Name: "bob", Count: 4},
	})
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(readme), example) {
		t.Fatalf("README is missing the fixture ranking:\n%s", example)
	}
	if !strings.Contains(string(readme), "not a live GitHub query") {
		t.Fatal("README example must say it is not a live query")
	}
}
