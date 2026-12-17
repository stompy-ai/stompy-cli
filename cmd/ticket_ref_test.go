package cmd

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stompy-ai/stompy-cli/internal/api"
)

// STOMPY-4192: every other door takes PREFIX-n and the ticket URL; the CLI refused them.

func TestParseTicketRefAcceptsTheThreeForms(t *testing.T) {
	cases := map[string]struct {
		id      int
		display string
	}{
		"42":        {42, ""},
		" 42 ":      {42, ""},
		"STOMPY-42": {42, "STOMPY-42"},
		"stompy-42": {42, "STOMPY-42"},
		"https://www.stompy.ai/@noisy-sea-1/stompy/t/STOMPY-42":  {42, "STOMPY-42"},
		"https://www.stompy.ai/@noisy-sea-1/stompy/t/STOMPY-42/": {42, "STOMPY-42"},
	}
	for in, want := range cases {
		id, display, err := parseTicketRef(in)
		if err != nil || id != want.id || display != want.display {
			t.Errorf("parseTicketRef(%q) = %d, %q, %v; want %d, %q", in, id, display, err, want.id, want.display)
		}
	}
	for _, bad := range []string{"0", "-3", "STOMPY-0", "STOMPY-", "abc", "42abc", ""} {
		if _, _, err := parseTicketRef(bad); err == nil {
			t.Errorf("parseTicketRef(%q) accepted a bad reference", bad)
		}
	}
}

func withTicketServer(t *testing.T, displayID string, status int, fn func()) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		io.WriteString(w, `{"id":42,"title":"t","status":"backlog","type":"task","priority":"medium","display_id":"`+displayID+`"}`)
	}))
	defer srv.Close()
	old := apiClient
	apiClient = api.NewClient(srv.URL, "tok", "dev", false)
	defer func() { apiClient = old }()
	fn()
}

func TestResolveTicketIDVerifiesThePrefixAgainstTheProject(t *testing.T) {
	withTicketServer(t, "STOMPY-42", 200, func() {
		if id, err := resolveTicketID("stompy", "STOMPY-42"); err != nil || id != 42 {
			t.Fatalf("matching prefix refused: %d %v", id, err)
		}
		_, err := resolveTicketID("stompy", "OTHER-42")
		if err == nil || !strings.Contains(err.Error(), "OTHER-42") || !strings.Contains(err.Error(), "STOMPY-42") {
			t.Fatalf("a foreign prefix must be refused, naming both tickets: %v", err)
		}
	})
}

func TestResolveTicketIDNumericNeedsNoRead(t *testing.T) {
	withTicketServer(t, "", 500, func() {
		if id, err := resolveTicketID("stompy", "42"); err != nil || id != 42 {
			t.Fatalf("numeric id must not depend on a read: %d %v", id, err)
		}
	})
}

func TestResolveTicketIDRefusesWhenThePrefixCannotBeVerified(t *testing.T) {
	withTicketServer(t, "", 404, func() {
		if _, err := resolveTicketID("stompy", "STOMPY-42"); err == nil {
			t.Fatal("an unverifiable prefix must be refused, not guessed")
		}
	})
}

func TestResolveTicketIDRefusesWhenTheServerReportsNoPrefix(t *testing.T) {
	withTicketServer(t, "", 200, func() {
		_, err := resolveTicketID("stompy", "STOMPY-42")
		if err == nil || !strings.Contains(err.Error(), "numeric ID 42") || !strings.Contains(err.Error(), "project stompy has no ticket prefix") {
			t.Fatalf("no display_id must refuse and name the numeric id: %v", err)
		}
	})
}
