package rank

import "testing"

func TestFromCountsOrdersByCountThenName(t *testing.T) {
	got := FromCounts(map[string]int{
		"zoe":  2,
		"amy":  5,
		"bob":  2,
		"cara": 5,
	})
	want := []Entry{
		{Name: "amy", Count: 5},
		{Name: "cara", Count: 5},
		{Name: "bob", Count: 2},
		{Name: "zoe", Count: 2},
	}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("entry %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}
