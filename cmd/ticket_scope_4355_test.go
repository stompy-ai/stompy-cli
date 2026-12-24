package cmd

import (
	"net/url"
	"strings"
	"testing"
)

func Test4355BareProjectChecksURLBeforeUsingTicketNumber(t *testing.T) {
	const link = "https://www.stompy.ai/@alice/demo/t/DEMO-2"
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"get", []string{"get", link}},
		{"update", []string{"update", link, "--priority", "high"}},
		{"move", []string{"move", link, "--status", "done"}},
		{"link", []string{"link", "add", "1", "--target", link, "--type", "related"}},
		{"batch", []string{"batch-archive", "1," + link, "--confirm"}},
	} {
		for _, project := range []string{"demo", "other"} {
			t.Run(tc.name+"/"+project, func(t *testing.T) {
				_, requests, err := runCLI(t, replyJSON(422, `{"detail":"project mismatch"}`), append([]string{"-p", project, "ticket"}, tc.args...)...)
				if len(requests) != 1 || requests[0].method != "GET" || requests[0].query.Has("owner") || requests[0].path != "/projects/"+project+"/tickets/"+url.PathEscape(link) {
					t.Fatalf("want only URL verification in my project, got %v (%v)", requests, err)
				}
				if err == nil || !strings.Contains(err.Error(), "alice/demo") || !strings.Contains(err.Error(), `"`+project+`"`) {
					t.Fatalf("want both scopes in refusal, got %v", err)
				}
			})
		}
	}
}
