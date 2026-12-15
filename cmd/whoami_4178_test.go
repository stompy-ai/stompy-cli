package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stompy-ai/stompy-cli/internal/config"
)

func TestWhoami4178(t *testing.T) {
	for _, tc := range []struct {
		name, token, profile string
		want                 int
	}{
		{"key", "synthetic-key", `{"internal_id":51,"user_id":"auth0|other","owner_id":10}`, 51},
		{"oauth", "active", `{"internal_id":5692,"user_id":"auth0|51","owner_id":10}`, 5692},
		{"legacy", "legacy", `{"user_id":"auth0|51","owner_id":10}`, 0},
		{"missing", "missing", `{}`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newSession3849(t, config.EnvStaging, "invalid_grant")
			args := []string{"whoami"}
			if tc.name == "oauth" {
				if err := config.SaveTokens(f.env, tc.token, "", time.Now().Add(time.Hour), "", ""); err != nil {
					t.Fatal(err)
				}
			} else {
				args = append(args, "--api-key", tc.token)
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer "+tc.token {
					t.Error("wrong identity")
				}
				switch r.URL.Path {
				case "/api/v1/billing/usage":
					fmt.Fprint(w, `{"tier":"beta","units_used":1}`)
				case "/api/v1/auth/me":
					if tc.name == "missing" {
						w.WriteHeader(404)
						return
					}
					fmt.Fprint(w, tc.profile)
				default:
					t.Errorf("unexpected request %s", r.URL.Path)
				}
			}))
			defer srv.Close()
			f.server = srv
			out, err := f.run(args...)
			var fields map[string]any
			if err != nil || json.Unmarshal([]byte(out), &fields) != nil || fields["Tier"] != "beta" || fields["Status"] == nil || fields["owner_id"] != nil || fields["user_id"] != nil {
				t.Fatalf("profile %q err %v", out, err)
			}
			id, ok := fields["internal_id"]
			if (tc.want == 0 && ok) || (tc.want > 0 && id != float64(tc.want)) {
				t.Errorf("caller id %v want %d", id, tc.want)
			}
		})
	}
}
