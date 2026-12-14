package cmd

import (
	"strings"
	"testing"
)

func TestRead3874_InvalidScopeBeforeHTTP(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"mixed", []string{"-p", "alpha", "--projects", "beta"}},
		{"empty", []string{"--projects", ""}},
		{"blank", []string{"--projects", "alpha, "}},
		{"empty-member", []string{"--projects", "alpha,,beta"}},
		{"wildcard-member", []string{"--projects", "*"}},
		{"cap", []string{"--projects", strings.Repeat("a,", 20) + "b"}},
		{"long", []string{"--projects", strings.Repeat("é", 1025)}},
		{"nul", []string{"--projects", "a\x00b"}},
		{"zero-total", []string{"-p", "*", "--limit", "0"}},
		{"total-cap", []string{"-p", "*", "--limit", "101"}},
		{"zero-per-project", []string{"-p", "*", "--per-project-limit", "0"}},
		{"per-project-cap", []string{"-p", "*", "--per-project-limit", "101"}},
		{"negative-page", []string{"-p", "*", "--project-offset", "-1"}},
		{"page-cap", []string{"-p", "*", "--project-offset", "2147483648"}},
		{"explicit-page", []string{"--projects", "alpha", "--project-offset", "1"}},
		{"unselected-budget", []string{"--per-project-limit", "20"}},
		{"unselected-page", []string{"--project-offset", "0"}},
		{"singular-budget", []string{"-p", "alpha", "--per-project-limit", "20"}},
		{"singular-page", []string{"-p", "alpha", "--project-offset", "0"}},
	}
	for _, operation := range []string{"board", "tickets"} {
		for _, tc := range cases {
			t.Run(operation+"/"+tc.name, func(t *testing.T) {
				defaults3874(t)
				command, _, body := read3874(operation)
				args := append(command, tc.args...)
				out, requests, err := runCLI(t, replyJSON(200, body), args...)
				if err == nil || !strings.Contains(err.Error(), "project read scope") || len(requests) != 0 || out != "" {
					t.Fatalf("invalid scope must refuse before HTTP: out=%q requests=%+v err=%v", out, requests, err)
				}
			})
		}
	}
}

func TestRead3874_InvalidFiltersBeforeHTTP(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"board-since", []string{"board", "read", "-p", "*", "--since", "bad"}},
		{"board-kinds", []string{"board", "read", "-p", "*", "--kinds", "unknown"}},
		{"tickets-type", []string{"ticket", "list", "-p", "*", "--type", "unknown"}},
		{"tickets-priority", []string{"ticket", "list", "-p", "*", "--priority", "unknown"}},
		{"tickets-fields", []string{"ticket", "list", "-p", "*", "--fields", "unknown"}},
		{"tickets-grep", []string{"ticket", "list", "-p", "*", "--grep", strings.Repeat("é", 201)}},
		{"tickets-offset-negative", []string{"ticket", "list", "-p", "*", "--offset", "-1"}},
		{"tickets-offset-cap", []string{"ticket", "list", "-p", "*", "--offset", "2147483648"}},
		{"tickets-singular-filter", []string{"ticket", "list", "-p", "alpha", "--tags", "beta"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, requests, err := runCLI(t, replyJSON(200, tickets3874Body), tc.args...)
			if err == nil || len(requests) != 0 || out != "" {
				t.Fatalf("invalid filter must refuse before HTTP: out=%q requests=%+v err=%v", out, requests, err)
			}
		})
	}
}

func TestRead3874_ControlLegacySelectionAndWire(t *testing.T) {
	for _, operation := range []string{"board", "tickets"} {
		for _, selection := range []string{"default", "explicit"} {
			t.Run(operation+"/"+selection, func(t *testing.T) {
				defaults3874(t)
				command, _, _ := read3874(operation)
				args := append([]string{"-o", "json"}, command...)
				project := "environment_wrong"
				if selection == "explicit" {
					args = append(args, "-p", "alpha")
					project = "alpha"
				}
				body, suffix, needle := `{"project":"mine","posts":[]}`, "/board", `"posts": []`
				if operation == "tickets" {
					body, suffix, needle = `{"tickets":[{"id":7,"title":"Legacy","type":"bug","status":"triage","priority":"high"}],"total":1}`, "/tickets", `"title": "Legacy"`
				}
				out, requests, err := runCLI(t, replyJSON(200, body), args...)
				if err != nil || len(requests) != 1 || requests[0].path != "/projects/"+project+suffix || !strings.Contains(out, needle) {
					t.Fatalf("legacy scope or shape changed: %q requests=%+v err=%v", out, requests, err)
				}
			})
		}
	}
}

func TestRead3874_ControlHTTPRefusalIsNotEmptySuccess(t *testing.T) {
	for _, operation := range []string{"board", "tickets"} {
		t.Run(operation, func(t *testing.T) {
			command, _, _ := read3874(operation)
			out, _, err := runCLI(t, replyJSON(403, `{"detail":"Scope refused","error_code":"PROJECT_NOT_FOUND"}`), append(command, "-p", "*", "--limit", "20")...)
			if err == nil || !strings.Contains(err.Error(), "PROJECT_NOT_FOUND") || out != "" {
				t.Fatalf("HTTP refusal became empty success: %q %v", out, err)
			}
		})
	}
}
