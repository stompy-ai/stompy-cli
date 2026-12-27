package cmd

import (
	"fmt"
	"strings"
	"testing"
)

func TestConflictScan4377(t *testing.T) {
	for _, status := range []string{"queued", "running", "failed", "incomplete", "completed"} {
		t.Run(status, func(t *testing.T) {
			body := fmt.Sprintf(`{"total":0,"conflicts":[],"scan":{"status":%q,"queued_at":"2026-12-25T10:00:00Z","finished_at":null,"notes_scanned":null}}`, status)
			if status == "completed" {
				body = strings.ReplaceAll(body, `"notes_scanned":null`, `"notes_scanned":6`)
			}
			out, _, err := runCLI(t, replyJSON(200, body), "-p", "p", "conflict", "list")
			if err != nil || !strings.Contains(out, status) {
				t.Fatalf("%v %q", err, out)
			}
			if status != "completed" && strings.Contains(out, "0 possible contradictions") {
				t.Fatal(out)
			}
			if status == "completed" && !strings.Contains(out, "6 notes") {
				t.Fatal(out)
			}
		})
	}
}

func TestIncompleteProgress4439(t *testing.T) {
	body := `{"total":0,"conflicts":[],"scan":{"status":"incomplete","notes_checked":0,"notes_total":9,"reason":"provider_unavailable"}}`
	out, _, err := runCLI(t, replyJSON(200, body), "-p", "p", "conflict", "list")
	if err != nil || !strings.Contains(out, "0 of 9 notes checked (provider unavailable)") || strings.Contains(out, "0 possible contradictions") {
		t.Fatalf("%v %q", err, out)
	}
}
