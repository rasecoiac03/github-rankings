package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rasecoiac03/github-rankings/internal/rank"
	"github.com/spf13/cobra"
)

func TestWriteRankingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ranking.csv")
	command := &cobra.Command{}
	command.Flags().String("format", "csv", "")
	command.Flags().String("output", path, "")

	err := writeRanking(command, "user", []rank.Entry{{Name: "amy, bee", Count: 3}})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "user,count\n\"amy, bee\",3\n"
	if string(data) != want {
		t.Fatalf("file = %q, want %q", data, want)
	}
}

func TestWriteRankingTop(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ranking.csv")
	command := &cobra.Command{}
	command.Flags().String("format", "csv", "")
	command.Flags().String("output", path, "")
	command.Flags().Int("top", 1, "")

	err := writeRanking(command, "user", []rank.Entry{
		{Name: "amy", Count: 3},
		{Name: "bob", Count: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "user,count\namy,3\n"
	if string(data) != want {
		t.Fatalf("file = %q, want %q", data, want)
	}
}
