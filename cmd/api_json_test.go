package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Compare the complete wire object, including fields the table doesn't know.
func TestAPIJSON4158(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(path, []byte("hi"), 0600); err != nil {
		t.Fatal(err)
	}
	const file = `{"id":7,"title":"note","size_bytes":2,"uploaded_at":"2026-01-02T03:04:05Z"}`
	const conflict = `{"id":"abc","confidence":0.95,"item_a":{"item_type":"context","item_id":2},"created_at":123.5}`
	const project = `{"name":"proj","created_at":"2026-01-02T03:04:05Z","kg":{"purpose":"demo","future":null}}`
	const ticket = `{"id":7,"title":"a ticket","status":"open","future":9007199254740993}`
	const context = `{"topic":"foo","version":"1.0","content":"hello","tags":["a","b"]}`
	const bug = `{"id":"abc","environment":{"go":true},"occurrences":2,"reporter_user_id":null}`
	for _, tc := range []struct{ command, body string }{
		{"file upload", `{"id":7,"metadata":{"size_bytes":2},"is_duplicate":false}`},
		{"file list", `{"documents":[` + file + `],"total":1}`},
		{"file get 7", file},
		{"conflict list", `{"conflicts":[` + conflict + `],"total":1}`},
		{"conflict get abc", conflict},
		{"project create proj", project},
		{"project create proj --shared", `{"name":"proj","project_id":"abc","role":"owner"}`},
		{"project list", `{"projects":[` + project + `],"total":1}`},
		{"project info proj", project},
		{"context list", `{"contexts":[` + context + `],"total":1}`},
		{"context recall foo", context},
		{"ticket get 7", ticket},
		{"ticket list", `{"columns":[{"status":"open","count":1,"tickets":[` + ticket + `]}],"total":1}`},
		{"ticket search demo", `{"tickets":[` + ticket + `],"total":1,"query":"demo"}`},
		{"bug list", `{"reports":[` + bug + `],"total":1}`},
		{"bug get abc", bug},
	} {
		t.Run(tc.command, func(t *testing.T) {
			args := append([]string{"-o", "json", "-p", "proj"}, strings.Fields(tc.command)...)
			if tc.command == "file upload" {
				args = append(args, path)
			}
			out, _, err := runCLI(t, replyJSON(200, tc.body), args...)
			if err != nil {
				t.Fatal(err)
			}
			assertAPIJSON(t, out, tc.body)
		})
	}
}

func assertAPIJSON(t *testing.T, got, want string) {
	t.Helper()
	decode := func(s string) any {
		if !json.Valid([]byte(s)) {
			t.Fatalf("invalid JSON: %s", s)
		}
		d := json.NewDecoder(strings.NewReader(s))
		d.UseNumber()
		var v any
		if err := d.Decode(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	if !reflect.DeepEqual(decode(got), decode(want)) {
		t.Errorf("want API response %s, got %s", want, got)
	}
}

func TestFilteredAPIJSON4158(t *testing.T) {
	const keep = `{"id":7,"status":"resolved","extra":9007199254740993}`
	const drop = `{"id":8,"status":"open"}`
	for _, tc := range []struct{ name, body, want string }{
		{"flat", `{"tickets":[` + drop + `,` + keep + `],"total":2}`, `{"tickets":[` + keep + `],"total":1}`},
		{"board", `{"columns":[{"status":"open","tickets":[` + drop + `]},{"status":"resolved","count":4,"has_more":true,"truncated_count":3,"tickets":[` + keep + `]}],"total":5,"extra":null}`, `{"columns":[{"status":"resolved","count":4,"has_more":true,"truncated_count":3,"tickets":[` + keep + `]}],"total":4,"extra":null}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, _, err := runCLI(t, replyJSON(200, tc.body), "-p", "proj", "-o", "json", "ticket", "list", "--status", "resolved")
			if err != nil {
				t.Fatal(err)
			}
			assertAPIJSON(t, out, tc.want)
		})
	}
}

func TestBugListPrivacy4158(t *testing.T) {
	out, _, err := runCLI(t, replyJSON(200, `{"reports":[{"id":"BUG-1","display_id":"B-1","user_email":"private@example.invalid"}],"total":1}`), "-o", "json", "bug", "list")
	if err != nil {
		t.Fatal(err)
	}
	assertAPIJSON(t, out, `{"reports":[{"id":"BUG-1","display_id":"B-1"}],"total":1}`)
}
