package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/auth"
)

// Run each real Cobra invocation in a clean process. stdout must be one
// JSON document, including any progress lines from below the command layer.
func TestCLI2010Child(t *testing.T) {
	if os.Getenv("STOMPY_TEST_2010") != "1" {
		return
	}
	loginBrowser = func(string) (*auth.TokenResponse, error) {
		return &auth.TokenResponse{AccessToken: "test-only", ExpiresIn: 3600}, nil
	}
	updateBinary = func(string) error { return nil }
	rootCmd.SetArgs(os.Args[3:])
	Execute()
	os.Exit(0)
}

func invoke2010(t *testing.T, handler http.HandlerFunc, args ...string) (string, string, error) {
	t.Helper()
	srv := httptest.NewServer(handler)
	defer srv.Close()
	home := t.TempDir()
	dir := filepath.Join(home, "repo")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for file, body := range map[string]string{"note.txt": "example", ".stompy.yaml": "version: 1\nenvironment: production\nprojects:\n  - address: '@alice/proj'\n    role: primary\n    default: true\n"} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	prefix := []string{"-test.run=^TestCLI2010Child$", "--", "--api-url", srv.URL, "--api-key", "test", "-o", "json", "-p", "proj"}
	cmd := exec.CommandContext(ctx, os.Args[0], append(prefix, args...)...)
	cmd.Env = []string{"STOMPY_TEST_2010=1", "HOME=" + home, "XDG_CONFIG_HOME=" + home, "PATH=" + os.Getenv("PATH")}
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}` + "\n")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	return string(out), stderr.String(), err
}

var arguments2010 = map[string]string{
	"login": "", "update": "",
	"account-key create":   "Pi --all --secret-only",
	"account-key list":     "",
	"account-key revoke":   accountID,
	"board post":           "--body hello",
	"board read":           "",
	"bug get":              "1",
	"bug list":             "",
	"channel":              "",
	"completion":           "fish",
	"config get":           "default_project",
	"config set":           "default_project proj",
	"config show":          "",
	"conflict detect":      "",
	"conflict get":         "1",
	"conflict list":        "",
	"conflict resolve":     "1 --resolution dismiss",
	"context batch":        "one two",
	"context dashboard":    "",
	"context explore":      "",
	"context lifecycle":    "topic --state active",
	"context links":        "topic",
	"context list":         "",
	"context lock":         "topic --content value",
	"context move":         "topic --to other",
	"context recall":       "topic",
	"context search":       "query",
	"context unlock":       "topic --force",
	"context update":       "topic --content value",
	"dream disposition":    "--proposal-id af394281-412b-4574-b4b2-b6d6893752cf --revision 7 --material-hash aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa --corpus-generation 37947082-c914-4efd-a3cb-ed06ea155212 --topic-generation 9 --choice keep --operation-key review7",
	"file delete":          "1 --confirm",
	"file get":             "1",
	"file retry":           "1",
	"file list":            "",
	"file upload":          "note.txt",
	"init":                 "-p @alice/proj --force",
	"logout":               "",
	"project aliases":      "proj",
	"project brief":        "",
	"project check":        "",
	"project create":       "proj",
	"project delete":       "proj --confirm",
	"project info":         "proj",
	"project key info":     "proj",
	"project key mint":     "proj",
	"project key request":  "proj",
	"project key revoke":   "proj",
	"project link":         "other --relation-type feeds",
	"project links":        "",
	"project list":         "",
	"project release-name": "old --confirm",
	"project rename":       "old proj",
	"project set-metadata": "--purpose demo",
	"project unlink":       "other",
	"project use":          "proj",
	"search":               "query",
	"ticket archive":       "1",
	"ticket batch-archive": "1,2",
	"ticket board":         "",
	"ticket claim":         "1",
	"ticket claim-next":    "--assignee dev",
	"ticket close":         "1",
	"ticket create":        "--title hello",
	"ticket get":           "1",
	"ticket delete":        "1",
	"ticket history":       "1",
	"ticket link add":      "1 --target 2 --type blocks",
	"ticket link list":     "1",
	"ticket link remove":   "1 2",
	"ticket list":          "",
	"ticket move":          "1 --status active",
	"ticket release":       "1",
	"ticket search":        "query",
	"ticket unarchive":     "1",
	"ticket update":        "1 --title hello",
	"version":              "",
	"whoami":               "",
}

func answer2010(name string) http.HandlerFunc {
	switch name {
	case "account-key create":
		return replyJSON(201, `{"key":{"id":"`+accountID+`"},"secret":"sak_synthetic"}`)
	case "account-key list":
		return replyJSON(200, `{"keys":[]}`)
	case "account-key revoke":
		return replyJSON(204, "")
	case "context explore", "context dashboard", "context batch", "project brief":
		return replyMCPText("project: proj\nresults:\n  topic:\n    version: \"1.0\"\n    found: true")
	case "project rename", "project release-name", "project aliases", "project check":
		return replyJSON(200, `{"success":true,"name":"proj","schema_name":"db","created_at":"2026-01-02T03:04:05Z","aliases":[],"released_alias":"old"}`)
	case "ticket link add":
		return replyJSON(201, `{"source_id":1,"target_id":2,"link_type":"blocks"}`)
	case "ticket link list":
		return replyJSON(200, `[]`)
	case "ticket claim", "ticket claim-next", "ticket release", "ticket archive", "ticket unarchive":
		return replyJSON(200, `{"status":"ok","ticket":{"id":1}}`)
	case "conflict resolve", "conflict get":
		return replyJSON(200, `{"id":"1","status":"resolved"}`)
	case "dream disposition":
		return replyJSON(200, receipt3513)
	case "context update":
		return replyJSON(200, `{"topic":"topic","version":"2.0"}`)
	default:
		return replyJSON(200, `{}`)
	}
}

func TestJSON2010EveryCommand(t *testing.T) {
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		for _, sub := range c.Commands() {
			walk(sub)
		}
		if !c.Runnable() || c.Name() == "help" {
			return
		}
		name := strings.TrimPrefix(c.CommandPath(), "stompy ")
		t.Run(strings.ReplaceAll(name, " ", "_"), func(t *testing.T) {
			extra, ok := arguments2010[name]
			if !ok {
				t.Fatalf("missing JSON invocation for %s", name)
			}
			out, stderr, err := invoke2010(t, answer2010(name), strings.Fields(name+" "+extra)...)
			if err != nil {
				t.Fatalf("error %v %.240s", err, stderr)
			}
			if !json.Valid([]byte(out)) {
				t.Fatalf("invalid JSON %.120q", out)
			}
		})
	}
	walk(rootCmd)
}
