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

// Top keeps the first n rows. n <= 0 keeps every row. Ties keep the order
// FromCounts already produced: count descending, then name ascending.
func Top(entries []Entry, n int) []Entry {
	if n <= 0 || n >= len(entries) {
		return entries
	}
	return entries[:n]
}
