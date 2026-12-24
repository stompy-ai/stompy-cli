package cmd

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

const accountID = "9a7e8d6a-9a7e-41a3-a8fa-5f927a8302de"

func TestAccountKeyCommands(t *testing.T) {
	for _, name := range []string{"create", "list", "revoke"} {
		t.Run(name, func(t *testing.T) {
			c, _, err := rootCmd.Find([]string{"account-key", name})
			if err != nil || c.Name() != name {
				t.Fatalf("missing account-key %s", name)
			}
			c, _, err = newAccountKeyCmd().Find([]string{name})
			if err != nil {
				t.Fatal(err)
			}
			minted := 0
			calls := 0
			defer withAPI(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Header.Get("Authorization") != "Bearer tok" {
					t.Error("wrong principal")
				}
				switch r.Method + " " + r.URL.Path {
				case "GET /account-keys/projects":
					w.Write([]byte(`{"projects":[{"address":"alice/foo","ref":"ref1"},{"address":"foo","ref":"ref2"}]}`))
				case "POST /account-keys":
					minted++
					var body struct {
						Name, Access, Scope string
						Projects            []string
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Name != "Pi" || body.Access != "read" || body.Scope != "selected" || len(body.Projects) != 1 || body.Projects[0] != "ref1" {
						t.Errorf("unexpected request %#v", body)
					}
					w.WriteHeader(201)
					w.Write([]byte(`{"key":{"id":"` + accountID + `","name":"Pi"},"secret":"sak_synthetic"}`))
				case "GET /account-keys":
					w.Write([]byte(`{"keys":[{"id":"` + accountID + `","name":"Pi","scope":"selected","access":"read","status":"active","projects":[{"address":"alice/foo"}]}]}`))
				case "DELETE /account-keys/" + accountID:
					w.WriteHeader(204)
				default:
					t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
					w.WriteHeader(400)
				}
			})()
			apiClient.Verbose = true
			args := []string{}
			if name == "create" {
				args = []string{"Pi"}
				c.Flags().Set("secret-only", "true")
				if err := c.Flags().Set("select", "alice/foo"); err != nil {
					t.Fatal(err)
				}
			} else if name == "revoke" {
				args = []string{accountID}
			}
			var out string
			stderr := captureStderr(t, func() {
				out = captureStdout(t, func() {
					if err := c.RunE(c, args); err != nil {
						t.Fatal(err)
					}
				})
			})
			if strings.Contains(stderr, "sak_synthetic") {
				t.Error("debug printed the secret")
			}
			if name == "create" {
				if minted != 1 || calls != 2 || strings.Count(out, "sak_synthetic") != 1 {
					t.Error("expected one mint and one display")
				}
			} else if calls != 1 || !strings.Contains(out, accountID) {
				t.Error("expected key id")
			}
		})
	}
}

func TestAccountKeyNoFallback(t *testing.T) {
	t.Setenv("STOMPY_API_KEY", "sak_example")
	token, err := resolveAuthToken()
	if err != nil || token != "sak_example" {
		t.Fatal("did not select explicit key")
	}
	calls := 0
	defer withAPI(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("Authorization") != "Bearer sak_example" {
			t.Error("changed principal")
		}
		w.WriteHeader(401)
	})()
	apiClient.AuthToken = token
	if err := apiClient.Get("/projects", nil, nil); err == nil || calls != 1 {
		t.Fatal("a refused key must end the request")
	}
}

func TestAccountKeyExplicitScope(t *testing.T) {
	for _, tc := range []struct {
		name      string
		args      []string
		wantCalls int
	}{
		{"empty", nil, 0},
		{"both", []string{"--select", "foo", "--all"}, 0},
		{"inaccessible", []string{"--select", "missing"}, 1},
		{"duplicate", []string{"--select", "foo", "--select", "foo"}, 1},
		{"expired", []string{"--all", "--expires-at", "2020-01-01T00:00:00Z"}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _, _ := newAccountKeyCmd().Find([]string{"create"})
			if err := c.ParseFlags(append(tc.args, "--secret-only")); err != nil {
				t.Fatal(err)
			}
			calls := 0
			defer withAPI(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != "GET" {
					t.Error("unexpected write")
				}
				w.Write([]byte(`{"projects":[{"address":"foo","ref":"a"}]}`))
			})()
			if err := c.RunE(c, []string{"Pi"}); err == nil || calls != tc.wantCalls {
				t.Fatalf("calls=%d, error=%v", calls, err)
			}
		})
	}
}

func TestAccountKeyNoRetry(t *testing.T) {
	for _, name := range []string{"create", "revoke"} {
		t.Run(name, func(t *testing.T) {
			c, _, _ := newAccountKeyCmd().Find([]string{name})
			calls := 0
			defer withAPI(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if name == "create" {
					var body struct {
						Access, Scope string
						Projects      []string
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Scope != "all" || body.Access != "read_write" || body.Projects == nil || len(body.Projects) > 0 {
						t.Errorf("unexpected: %#v", body)
					}
				}
				w.WriteHeader(503)
			})()
			if name == "create" {
				if err := c.ParseFlags([]string{"--all", "--write", "--secret-only"}); err != nil {
					t.Fatal(err)
				}
			}
			if err := c.RunE(c, []string{accountID}); err == nil || calls != 1 {
				t.Errorf("calls=%d err=%v", calls, err)
			}
		})
	}
}
