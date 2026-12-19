package cmd

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"gopkg.in/yaml.v3"
)

// Execute each command in its own process: one post-write panic must not
// prevent the remaining readers from being checked.
func TestWireYAML4218(t *testing.T) {
	const context = `{"topic":"foo","version":"1.0","notes":["hint"],"extra":null}`
	const file = `{"id":7,"title":"file","metadata":{"size_bytes":2}}`
	const project = `{"name":"proj","role":"owner","extra":false}`
	const conflict = `{"id":"abc","confidence":0.95,"created_at":123.5}`
	const ticket = `{"id":7,"title":"hello","status":"open","future":9007199254740993}`
	const nested = `{"status":"ok","ticket":` + ticket + `,"extra":null}`
	const board = `{"columns":[{"status":"open","tickets":[` + ticket + `]}],"total":1}`
	const bug = `{"id":"abc","environment":{"go":true},"occurrences":2,"reporter_user_id":null}`
	for _, tc := range []struct{ command, body string }{
		{"context lock foo --content yes", context},
		{"context update foo --content yes", context},
		{"context list", `{"contexts":[` + context + `],"total":1}`},
		{"context recall foo", context},
		{"file upload note.txt", file},
		{"file list", `{"documents":[` + file + `],"total":1}`},
		{"file get 7", file},
		{"project create proj", project},
		{"project create proj --shared", project},
		{"project list", `{"projects":[` + project + `],"total":1}`},
		{"project info proj", project},
		{"conflict list", `{"conflicts":[` + conflict + `],"total":1}`},
		{"conflict get abc", conflict},
		{"conflict resolve abc --resolution dismiss", conflict},
		{"bug get abc", bug},
		{"bug list", `{"reports":[` + bug + `],"total":1}`},
		{"ticket get 7", ticket},
		{"ticket create --title hello", ticket},
		{"ticket update 7 --title hello", ticket},
		{"ticket move 7 --status open", ticket},
		{"ticket close 7", ticket},
		{"ticket list", board},
		{"ticket search demo", `{"tickets":[` + ticket + `],"total":1,"query":"demo"}`},
		{"ticket board", board},
		{"ticket claim 7", nested},
		{"ticket release 7", nested},
		{"ticket claim-next --assignee lane", nested},
		{"ticket archive 7", nested},
		{"ticket unarchive 7", nested},
	} {
		t.Run(tc.command, func(t *testing.T) {
			checkWireYAML4218(t, tc.command, tc.body, tc.body)
		})
	}
}

func checkWireYAML4218(t *testing.T, command, body, want string) {
	t.Helper()
	args := append([]string{"-o", "yaml"}, strings.Fields(command)...)
	var requests atomic.Int32
	reply := replyJSON(200, body)
	out, stderr, err := invoke2010(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		reply(w, r)
	}, args...)
	if err != nil {
		t.Fatalf("want exit 0, got %v: %.180s", err, stderr)
	}
	if n := requests.Load(); n != 1 {
		t.Fatalf("got %d requests, want one", n)
	}
	assertReceiptContent(t, "yaml", out, want)
}

func assertReceiptContent(t *testing.T, format, out, want string) {
	t.Helper()
	if format == "json" {
		assertAPIJSON(t, out, want)
		return
	}
	var value any
	if err := yaml.Unmarshal([]byte(out), &value); err != nil {
		t.Fatalf("invalid YAML: %v: %q", err, out)
	}
	got, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	assertAPIJSON(t, string(got), want)
}

func TestYAMLReceiptFilters4218(t *testing.T) {
	const private = `{"id":"abc","user_email":"private@example.invalid","display_id":"B-1"}`
	const public = `{"id":"abc","display_id":"B-1"}`
	checkWireYAML4218(t, "bug get abc", private, public)
	checkWireYAML4218(t, "bug list", `{"reports":[`+private+`],"total":1}`, `{"reports":[`+public+`],"total":1}`)
	const kept = `{"status":"open","count":3,"tickets":[{"id":7,"extra":9007199254740993}]}`
	checkWireYAML4218(t, "ticket list --status open", `{"columns":[{"status":"done"},`+kept+`],"total":4}`, `{"columns":[`+kept+`],"total":3}`)
}
