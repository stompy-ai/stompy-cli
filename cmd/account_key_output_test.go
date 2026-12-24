package cmd

import (
	"fmt"
	"net/http"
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
