package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestAccountKeyRedirectRequiresOptIn(t *testing.T) {
	for _, format := range []string{"table", "json", "yaml"} {
		t.Run(format, func(t *testing.T) {
			calls := 0
			defer withAPI(t, func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(201) })()
			c, _, _ := newAccountKeyCmd().Find([]string{"create"})
			c.Flags().Set("all", "true")
			withOutputFormat(format, func() {
				out := captureStdout(t, func() {
					err := c.RunE(c, []string{"Pi"})
					if err == nil || !strings.Contains(err.Error(), "--secret-only") {
						t.Error("expected redirect refusal")
					}
				})
				if out != "" || calls != 0 {
					t.Error("must refuse before mint")
				}
			})
		})
	}
}

func TestAccountKeySecretOnly(t *testing.T) {
	const secret = "sak_synthetic"
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"created", 201, `{"key":{"id":"` + accountID + `"},"secret":"` + secret + `"}`},
		{"refused", 409, `{"detail":{"message":"` + secret + `","code":"SCOPE_CHANGED"}}`},
		{"gateway", 502, secret},
		{"truncated", 201, `{"secret":"` + secret + `"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			defer withAPI(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			})()
			c, _, _ := newAccountKeyCmd().Find([]string{"create"})
			if err := c.ParseFlags([]string{"--all", "--secret-only"}); err != nil {
				t.Fatal(err)
			}
			apiClient.Verbose = true
			var out string
			var err error
			stderr := captureStderr(t, func() { out = captureStdout(t, func() { err = c.RunE(c, []string{"Pi"}) }) })
			if calls != 1 || strings.Contains(stderr+fmt.Sprint(err), secret) {
				t.Error("unexpected retry or disclosure")
			}
			if tc.name == "created" {
				if err != nil || out != secret+"\n" {
					t.Error("script must receive only the secret")
				}
			} else if err == nil || out != "" {
				t.Error("expected a safe refusal without output")
			}
		})
	}
}

func TestAccountKeyNestedRefusal(t *testing.T) {
	defer resetLifecycleFlags(t, rootCmd)
	for _, tc := range []struct {
		name          string
		args          []string
		status        int
		code, message string
	}{
		{"list", []string{"list"}, 403, "INTERACTIVE_REQUIRED", "Sign in to manage keys."},
		{"picker", []string{"create", "Pi", "--select", "foo", "--secret-only"}, 503, "KEY_SERVICE_UNAVAILABLE", "Could not verify key access."},
		{"mint", []string{"create", "Pi", "--all", "--secret-only"}, 409, "SCOPE_CHANGED", "Project access changed. Start over."},
		{"revoke", []string{"revoke", accountID}, 404, "KEY_NOT_FOUND", "Key not found."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := fmt.Sprintf(`{"detail":{"code":%q,"message":%q}}`, tc.code, tc.message)
			out, requests, err := runCLI(t, replyJSON(tc.status, body), append([]string{"account-key"}, tc.args...)...)
			want := fmt.Sprintf("API error %d [%s]: %s", tc.status, tc.code, tc.message)
			if err == nil || err.Error() != want || out != "" || len(requests) != 1 {
				t.Fatalf("err=%v stdout=%q requests=%d", err, out, len(requests))
			}
		})
	}
}

func TestAccountKeyProjectLabels(t *testing.T) {
	defer resetLifecycleFlags(t, rootCmd)
	for _, tc := range []struct {
		name, projects string
		want           string
	}{
		{"empty", `[]`, "No projects left"},
		{"one", `[{"address":null,"ref":"opaque"}]`, "1 project cannot be named right now"},
		{"mixed", `[{"address":null},{"address":"alice/foo"},{"address":null}]`, "selected (alice/foo) 2 projects cannot be named right now"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := `{"keys":[{"id":"` + accountID + `","name":"Pi","scope":"selected","access":"read","status":"active","projects":` + tc.projects + `}]}`
			out, _, err := runCLI(t, replyJSON(200, body), "account-key", "list")
			if err != nil || strings.Contains(out, "opaque") {
				t.Fatal(err, out)
			}
			// Read the Projects column across wrapped table rows.
			var words []string
			for _, line := range strings.Split(out, "\n") {
				cells := strings.Split(line, "│")
				if len(cells) > 4 && !strings.Contains(line, "PROJECTS") {
					words = append(words, strings.Fields(cells[4])...)
				}
			}
			if got := strings.Join(words, " "); got != tc.want {
				t.Fatalf("projects %q, want %q", got, tc.want)
			}
			raw, _, err := runCLI(t, replyJSON(200, body), "account-key", "list", "-o", "json")
			if err != nil || !jsonEqualForKeyList(raw, body) {
				t.Fatalf("JSON receipt changed: %v %s", err, raw)
			}
		})
	}
}

func jsonEqualForKeyList(a, b string) bool {
	var x, y any
	return json.Unmarshal([]byte(a), &x) == nil && json.Unmarshal([]byte(b), &y) == nil && reflect.DeepEqual(x, y)
}
