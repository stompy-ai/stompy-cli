package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestPersonalShareHint(t *testing.T) {
	var buf bytes.Buffer
	projectCmd.SetOut(&buf)
	defer projectCmd.SetOut(nil)
	if err := projectCmd.Help(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "To share a personal project, open it on the website and choose Share, or use REST.") {
		t.Fatal(buf.String())
	}
}
