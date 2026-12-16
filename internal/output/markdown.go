package output

import (
	"fmt"
	"strings"

	"github.com/rasecoiac03/github-rankings/internal/rank"
)

// Markdown renders a ranking table. column is the header of the name field.
func Markdown(column string, entries []rank.Entry) string {
	var b strings.Builder
	fmt.Fprintf(&b, "| %s | count |\n| ---- | ----- |", column)
	for _, entry := range entries {
		fmt.Fprintf(&b, "\n| %s | %d |", entry.Name, entry.Count)
	}
	return b.String()
}
