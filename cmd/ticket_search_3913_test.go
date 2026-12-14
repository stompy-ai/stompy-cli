package cmd

import (
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

const search3913Body = `{"query":"needle","total":2,"limit":20,"per_project_limit":20,"projects":[{"project":"alpha","address":"@alice/alpha","prefix":"A","tickets":[{"id":7,"display_id":"A-7","title":"Alpha match","type":"bug","status":"parked","priority":"high","url":"https://example.invalid/alpha/7"}],"total":1,"has_more":false,"url_template":"https://example.invalid/alpha/{id}"},{"project":"beta","address":"@bob/beta","prefix":"B","tickets":[{"id":7,"display_id":"B-7","title":"Beta match","type":"task","status":"backlog","priority":"low","url":"https://example.invalid/beta/7"}],"total":1,"has_more":true,"url_template":"https://example.invalid/beta/{id}"},{"project":"empty","address":"@alice/empty","prefix":"E","tickets":[],"total":0,"has_more":false}],"skipped_projects":[{"project":"requested-private","code":"PROJECT_NOT_FOUND","message":"Project not found"}],"partial":true,"has_more_projects":true,"next_project_offset":20}`

func search3913Default(t *testing.T) {
	t.Helper()
	old := viper.Get("default_project")
	viper.Set("default_project", "configured_wrong")
	t.Cleanup(func() { viper.Set("default_project", old) })
	t.Setenv("STOMPY_PROJECT", "environment_wrong")
}

func TestTicket3913_ScopeRequest(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want url.Values
	}{
		{"omitted", nil, url.Values{"query": {"needle"}, "limit": {"20"}, "per_project_limit": {"20"}, "project_offset": {"0"}}},
		{"wildcard", []string{"-p", "*"}, url.Values{"query": {"needle"}, "project": {"*"}, "limit": {"20"}, "per_project_limit": {"20"}, "project_offset": {"0"}}},
		{"explicit-list", []string{"--projects", "alpha,@bob/beta"}, url.Values{"query": {"needle"}, "projects": {"alpha", "@bob/beta"}, "limit": {"20"}, "per_project_limit": {"20"}, "project_offset": {"0"}}},
		{"filters", []string{"--projects", "@alice/alpha", "--type", "bug", "--status", "parked", "--limit", "6", "--per-project-limit", "3"}, url.Values{"query": {"needle"}, "projects": {"@alice/alpha"}, "type": {"bug"}, "status": {"parked"}, "limit": {"6"}, "per_project_limit": {"3"}, "project_offset": {"0"}}},
		{"project-page", []string{"--project-offset", "20"}, url.Values{"query": {"needle"}, "limit": {"20"}, "per_project_limit": {"20"}, "project_offset": {"20"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			search3913Default(t)
			args := append([]string{"-o", "json", "ticket", "search", "needle"}, tc.args...)
			_, reqs, err := runCLI(t, replyJSON(200, search3913Body), args...)
			if err != nil {
				t.Fatal(err)
			}
			if len(reqs) != 1 || reqs[0].method != http.MethodGet || reqs[0].path != "/tickets/search" || !reflect.DeepEqual(reqs[0].query, tc.want) {
				t.Fatalf("request=%+v; want GET /tickets/search %v", reqs, tc.want)
			}
		})
	}
}

func TestTicket3913_JSONPreservesGroupedShape(t *testing.T) {
	search3913Default(t)
	out, _, err := runCLI(t, replyJSON(200, search3913Body), "-o", "json", "ticket", "search", "needle")
	if err != nil {
		t.Fatal(err)
	}
	var got, want any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err, out)
	}
	if err := json.Unmarshal([]byte(search3913Body), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("grouped JSON lost identity, skips, empty group or paging: %s", out)
	}
}

func TestTicket3913_TableNamesEveryGroupAndRefusal(t *testing.T) {
	search3913Default(t)
	out, _, err := runCLI(t, replyJSON(200, search3913Body), "ticket", "search", "needle")
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"@alice/alpha", "A-7", "Alpha match", "@bob/beta", "B-7", "Beta match", "@alice/empty", "0 tickets", "requested-private", "PROJECT_NOT_FOUND", "Project not found", "Partial", "--project-offset 20", "more matches"} {
		if !strings.Contains(out, text) {
			t.Errorf("output missing %q: %s", text, out)
		}
	}
}

func TestTicket3913_InvalidScopeMakesNoRequest(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"mixed", []string{"-p", "alpha", "--projects", "beta"}},
		{"empty", []string{"--projects", ""}},
		{"blank", []string{"--projects", "alpha, "}},
		{"empty-member", []string{"--projects", "alpha,,beta"}},
		{"cap", []string{"--projects", strings.Repeat("a,", 20) + "b"}},
		{"zero-total", []string{"--limit", "0"}},
		{"total-cap", []string{"--limit", "101"}},
		{"zero-per-project", []string{"--per-project-limit", "0"}},
		{"per-project-cap", []string{"--per-project-limit", "101"}},
		{"negative-page", []string{"--project-offset", "-1"}},
		{"page-cap", []string{"--project-offset", "2147483648"}},
		{"explicit-page", []string{"--projects", "alpha", "--project-offset", "20"}},
		{"singular-page", []string{"-p", "alpha", "--project-offset", "20"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			search3913Default(t)
			args := append([]string{"-o", "json", "ticket", "search", "needle"}, tc.args...)
			out, reqs, err := runCLI(t, replyJSON(200, search3913Body), args...)
			if err == nil || !strings.Contains(err.Error(), "search scope") || len(reqs) != 0 || out != "" {
				t.Fatalf("invalid scope must name search scope and make no HTTP call: out=%q req=%+v err=%v", out, reqs, err)
			}
		})
	}
}

func TestTicket3913_ControlExplicitProjectKeepsAPIShape(t *testing.T) {
	search3913Default(t)
	out, reqs, err := runCLI(t, replyJSON(200, `{"tickets":[{"id":7,"title":"Singular","type":"bug","status":"triage","priority":"high"}],"total":1,"query":"needle"}`), "-p", "alpha", "-o", "json", "ticket", "search", "needle")
	if err != nil {
		t.Fatal(err)
	}
	if len(reqs) != 1 || reqs[0].path != "/projects/alpha/tickets/search" {
		t.Fatalf("%+v", reqs)
	}
	var result struct {
		Tickets []map[string]any `json:"tickets"`
	}
	if err := json.Unmarshal([]byte(out), &result); err != nil || len(result.Tickets) != 1 || result.Tickets[0]["id"] != float64(7) || result.Tickets[0]["title"] != "Singular" {
		t.Fatalf("single-project search response changed: %s, %v", out, err)
	}
}

func TestTicket3913_ControlRefusalIsNotEmptySuccess(t *testing.T) {
	search3913Default(t)
	out, _, err := runCLI(t, replyJSON(503, `{"detail":"inventory unavailable","error_code":"PROJECT_DISCOVERY_FAILED"}`), "-o", "json", "ticket", "search", "needle")
	if err == nil || !strings.Contains(err.Error(), "PROJECT_DISCOVERY_FAILED") || out != "" {
		t.Fatalf("out=%q err=%v", out, err)
	}
}
