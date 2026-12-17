package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"

	"github.com/rasecoiac03/github-rankings/internal/rank"
)

// Write renders entries in format to w.
// format is markdown, json, or csv. markdown is the default.
func Write(w io.Writer, format, column string, entries []rank.Entry) error {
	switch format {
	case "", "markdown":
		_, err := fmt.Fprintln(w, Markdown(column, entries))
		return err
	case "json":
		rows := make([]row, len(entries))
		for i, entry := range entries {
			rows[i] = row{Name: entry.Name, Count: entry.Count}
		}
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(rows)
	case "csv":
		out := csv.NewWriter(w)
		if err := out.Write([]string{column, "count"}); err != nil {
			return err
		}
		for _, entry := range entries {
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

type row struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}
