package cmd

import (
	"bytes"
	"testing"
)

func TestVersionPrintsDevByDefault(t *testing.T) {
	buf := &bytes.Buffer{}
	versionCmd.SetOut(buf)
	if err := versionCmd.RunE(versionCmd, nil); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "dev\n" {
		t.Fatalf("version = %q", buf.String())
	}
}
