package rank

import "sort"

// Entry is one row of a ranking.
type Entry struct {
	Name  string
	Count int
}

// FromCounts ranks names by count descending, then name ascending.
func FromCounts(counts map[string]int) []Entry {
	entries := make([]Entry, 0, len(counts))
	for name, count := range counts {
		entries = append(entries, Entry{Name: name, Count: count})
	}
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Count != entries[j].Count {
			return entries[i].Count > entries[j].Count
		}
		return entries[i].Name < entries[j].Name
	})
	return entries
}
