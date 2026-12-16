package output

import (
	"testing"

	"github.com/rasecoiac03/github-rankings/internal/rank"
)

func TestMarkdown(t *testing.T) {
	got := Markdown("user", []rank.Entry{{Name: "amy", Count: 3}, {Name: "bob", Count: 1}})
	want := "| user | count |\n| ---- | ----- |\n| amy | 3 |\n| bob | 1 |"
	if got != want {
		t.Fatalf("markdown = %q, want %q", got, want)
	}
}
