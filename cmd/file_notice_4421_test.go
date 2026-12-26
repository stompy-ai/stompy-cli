package cmd

import (
	"strings"
	"testing"
)

func TestFileNotice4421(t *testing.T) {
	const notice = "Page 5 is too blurred to read."
	const record = `{"id":44,"title":"scan.pdf","processing_status":"complete","progress_detail":"Page 5 is too blurred to read."}`
	for _, verb := range []string{"get", "list"} {
		t.Run(verb, func(t *testing.T) {
			args := []string{"-p", "demo", "file", verb}
			body := record
			if verb == "list" {
				body = `{"documents":[` + record + `],"total":1}`
			} else {
				args = append(args, "44")
			}
			out, _, err := runCLI(t, replyJSON(200, body), args...)
			if err != nil || !strings.Contains(out, notice) {
				t.Fatalf("%v %s", err, out)
			}
		})
	}
}
