package cmd

import (
	"net/http"
	"strings"
	"testing"
)

func TestEditGatewayWarning4285(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"ticket", []string{"-p", "proj", "ticket", "update", "7", "--priority", "high"}},
		{"project", []string{"project", "set-metadata", "proj", "--purpose", "ship it"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, requests, err := runCLI(t, replyJSON(http.StatusGatewayTimeout, "{}"), tc.args...)
			if len(requests) != 1 || out != "" || err == nil || !strings.Contains(err.Error(), "may have been saved") {
				t.Fatalf("requests=%d stdout=%q err=%v", len(requests), out, err)
			}
		})
	}
}
