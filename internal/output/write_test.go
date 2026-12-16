package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rasecoiac03/github-rankings/internal/rank"
)

func TestWriteFormats(t *testing.T) {
	entries := []rank.Entry{{Name: "last, first", Count: 2}, {Name: "amy", Count: 1}}

	var markdown bytes.Buffer
	if err := Write(&markdown, "markdown", "user", entries); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(markdown.String(), "| last, first | 2 |") {
		t.Fatalf("markdown = %q", markdown.String())
	}

	var js bytes.Buffer
	if err := Write(&js, "json", "user", entries); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(js.String(), `"name": "last, first"`) || !strings.Contains(js.String(), `"count": 2`) {
		t.Fatalf("json = %q", js.String())
	}

	var sheet bytes.Buffer
	if err := Write(&sheet, "csv", "user", entries); err != nil {
		t.Fatal(err)
	}
	want := "user,count\n\"last, first\",2\namy,1\n"
	if sheet.String() != want {
		t.Fatalf("csv = %q, want %q", sheet.String(), want)
	}
}

func TestWriteRejectsUnknownFormat(t *testing.T) {
	err := Write(&bytes.Buffer{}, "yaml", "user", nil)
	if err == nil {
		t.Fatal("expected error")
	}
}
