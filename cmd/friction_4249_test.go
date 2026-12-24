package cmd

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/stompy-ai/stompy-cli/internal/output"
)

func Test4249LinkDisplayTarget(t *testing.T) {
	for _, tc := range []struct {
		ref    string
		status int
		want   string
	}{
		{"DRM3-2", 200, ""}, {"OTHER-2", 200, "not a ticket of project dairy"}, {"UNKNOWN-2", 404, "could not verify UNKNOWN-2"},
	} {
		t.Run(tc.ref, func(t *testing.T) {
			_, calls, err := runCLI(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "GET" {
					replyJSON(tc.status, `{"id":2,"display_id":"DRM3-2"}`)(w, r)
					return
				}
				replyJSON(201, `{"source_id":5,"target_id":2,"link_type":"blocks"}`)(w, r)
			}, "-p", "dairy", "ticket", "link", "add", "5", "--target", tc.ref, "--type", "blocks")
			if len(calls) == 0 || calls[0].method != "GET" || calls[0].path != "/projects/dairy/tickets/2" {
				t.Fatalf("target verification: %+v, %v", calls, err)
			}
			if tc.want != "" {
				if len(calls) != 1 || err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("expected refusal before write, got %+v %v", calls, err)
				}
				return
			}
			if err != nil || len(calls) != 2 || calls[1].method != "POST" || calls[1].path != "/projects/dairy/tickets/5/links" {
				t.Fatalf("link: %+v %v", calls, err)
			}
			var body map[string]any
			if json.Unmarshal([]byte(calls[1].body), &body) != nil || body["target_id"] != float64(2) {
				t.Fatal(calls[1].body)
			}
		})
	}
}

func Test4249UpdateStdin(t *testing.T) {
	for _, tc := range []struct {
		name, data string
		explicit   bool
	}{
		{"open", "", false}, {"pipe", "milk\n", true}, {"empty", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			old := os.Stdin
			os.Stdin = r
			defer func() { os.Stdin = old; r.Close(); w.Close() }()
			args := []string{"-p", "dairy", "context", "update", "plan", "--priority", "reference"}
			if tc.explicit {
				args = append(args, "--content", "-")
				if _, err = w.WriteString(tc.data); err != nil {
					t.Fatal(err)
				}
				w.Close()
			}
			// Keep the idle writer open until the command returns or the watchdog releases it.
			watchdog := time.AfterFunc(2*time.Second, func() { w.Close() })
			_, _, call, err := runLifecycle(t, replyJSON(200, `{"topic":"plan","version":"2"}`), args...)
			if !watchdog.Stop() {
				t.Fatal("blocked on an idle pipe")
			}
			if tc.data == "" {
				if err == nil || !strings.Contains(err.Error(), "--content") || call.method != "" {
					t.Fatalf("expected local usage error, got %+v %v", call, err)
				}
			} else if err != nil || call.body["content"] != tc.data {
				t.Fatalf("piped update: %+v %v", call, err)
			}
		})
	}
}

func Test4249PlainOutput(t *testing.T) {
	if os.Getenv("STOMPY_TEST_4249") == "1" {
		table := &output.TableFormatter{}
		os.Stdout.WriteString(table.FormatTable([]string{"STATUS"}, [][]string{{output.ColorStatus("done")}}))
		os.Stdout.WriteString(output.Success("saved"))
		os.Stderr.WriteString(output.Error("Error:"))
		return
	}
	for _, noColor := range []string{"", "1"} {
		t.Run("NO_COLOR="+noColor, func(t *testing.T) {
			child := exec.Command(os.Args[0], "-test.run=^Test4249PlainOutput$")
			child.Env = append(os.Environ(), "STOMPY_TEST_4249=1", "TERM=xterm", "FORCE_COLOR=1", "NO_COLOR="+noColor)
			out, err := child.CombinedOutput()
			if err != nil || strings.Contains(string(out), "\x1b") || !strings.Contains(string(out), "done") || !strings.Contains(string(out), "savedError:") {
				t.Fatalf("captured output %q, err %v", out, err)
			}
		})
	}
}
