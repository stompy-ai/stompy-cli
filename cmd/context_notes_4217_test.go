package cmd

import (
	"fmt"
	"testing"

	"github.com/stompy-ai/stompy-cli/internal/output"
)

func TestContextWriteNotes4217(t *testing.T) {
	const two = `["Use a stable topic.","Consider a shorter body."]`
	for _, action := range []struct{ verb, past, url string }{
		{"lock", "locked", "https://example.test/foo"},
		{"update", "updated", ""},
	} {
		for _, tc := range []struct{ name, notes, format, wantErr string }{
			{"two", two, "table", "note: Use a stable topic.\nnote: Consider a shorter body.\n"},
			{"empty", "[]", "table", ""},
			{"json", two, "json", ""},
		} {
			t.Run(action.verb+"/"+tc.name, func(t *testing.T) {
				body := fmt.Sprintf(`{"topic":"foo","version":"1.0","url":%q,"notes":%s,"future":null}`, action.url, tc.notes)
				out, stderr, _, err := runLifecycle(t, replyJSON(200, body), "-p", "proj", "-o", tc.format, "context", action.verb, "foo", "--content", "yes")
				if err != nil {
					t.Fatal(err)
				}
				if stderr != tc.wantErr {
					t.Errorf("stderr = %q, want %q", stderr, tc.wantErr)
				}
				if tc.format == "json" {
					assertAPIJSON(t, out, body)
					return
				}
				want := fmt.Sprintf("%s Context %s: %s (version 1.0)\n", output.Success("✓"), action.past, output.Teal("foo"))
				if action.url != "" {
					want += action.url + "\n"
				}
				if out != want {
					t.Errorf("stdout = %q, want %q", out, want)
				}
			})
		}
	}
}
