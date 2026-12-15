package cmd

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stompy-ai/stompy-cli/internal/config"
)

func TestWhoamiHalfUnits4134(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/auth/me" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.URL.Path != "/billing/usage" {
			t.Errorf("path %s", r.URL.Path)
		}
		fmt.Fprint(w, `{"tier":"pro","units_used":12.5,"cap":300,"unit_weights":{"context":1,"document":1,"ticket":0.5}}`)
	}))
	defer srv.Close()
	if err := config.Load(); err != nil {
		t.Fatal(err)
	}
	key, url := flagAPIKey, flagAPIURL
	flagAPIKey, flagAPIURL = "test", srv.URL
	defer func() { flagAPIKey, flagAPIURL = key, url }()
	out := captureStdout(t, func() {
		if err := whoamiCmd.RunE(whoamiCmd, nil); err != nil {
			t.Fatal(err)
		}
	})
	for _, part := range []string{"12.5 / 300", "ticket", "0.5", "document", "context"} {
		if !strings.Contains(strings.ToLower(out), part) {
			t.Errorf("missing %q in %q", part, out)
		}
	}
}
