package cmd

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestLink4109ContextRoundTrip(t *testing.T) {
	for _, version := range []string{"latest", "v1.10"} {
		t.Run(version, func(t *testing.T) {
			args := []string{"-p", "proj", "ticket", "link", "add", "7", "--context", "rules", "--type", "requires"}
			want := map[string]string{"context_label": "rules", "link_type": "requires"}
			if version != "latest" {
				args = append(args, "--version", version)
				want["context_version"] = version
			}
			row := fmt.Sprintf(`{"id":8,"ticket_id":7,"kind":"context","link_type":"requires","context_label":"rules","context_version":%q,"relation":"requires"}`, version)
			out, reqs, err := runCLI(t, replyJSON(201, row), args...)
			if err != nil || len(reqs) != 1 || reqs[0].method != "POST" || reqs[0].path != "/projects/proj/tickets/7/links" {
				t.Fatalf("request %v %+v", err, reqs)
			}
			var body map[string]string
			if err := json.Unmarshal([]byte(reqs[0].body), &body); err != nil || !reflect.DeepEqual(body, want) {
				t.Fatalf("body %v %v", body, err)
			}
			if !strings.Contains(out, "#7 -[requires]-> rules@"+version) {
				t.Fatal(out)
			}
			list, _, err := runCLI(t, replyJSON(200, "["+row+"]"), "-p", "proj", "ticket", "link", "list", "7")
			if err != nil || !strings.Contains(list, "rules@"+version) || !strings.Contains(list, "requires") {
				t.Fatalf("list %v %q", err, list)
			}
		})
	}
}

func TestLink4109RejectsWrongTargetBeforePOST(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		flags      []string
	}{
		{"blocksContext", "blocks", []string{"--context", "rules", "--type", "blocks"}},
		{"unknown", "other", []string{"--context", "rules", "--type", "other"}},
		{"requiresTicket", "requires", []string{"--target", "8", "--type", "requires"}},
		{"mixed", "--target", []string{"--target", "8", "--context", "rules", "--type", "related"}},
		{"pinOnTicket", "--context", []string{"--target", "8", "--type", "blocks", "--version", "v1"}},
		{"blankPin", "--version", []string{"--context", "rules", "--type", "requires", "--version", " "}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"-p", "proj", "ticket", "link", "add", "7"}, tc.flags...)
			_, reqs, err := runCLI(t, replyJSON(201, "{}"), args...)
			if err == nil || !strings.Contains(err.Error(), tc.want) || len(reqs) > 0 {
				t.Fatalf("err=%v requests=%v", err, reqs)
			}
		})
	}
}

func TestLink4109TicketBlocksUnchanged(t *testing.T) {
	out, reqs, err := runCLI(t, replyJSON(201, `{"source_id":7,"target_id":8,"link_type":"blocks"}`), "-p", "proj", "ticket", "link", "add", "7", "--target", "8", "--type", "blocks")
	if err != nil || len(reqs) != 1 || reqs[0].body != `{"target_id":8,"link_type":"blocks"}` || !strings.Contains(out, "#7 -[blocks]-> #8") {
		t.Fatalf("%v %v %q", err, reqs, out)
	}
}

func TestLink4109NoFalseSuccess(t *testing.T) {
	for _, row := range []string{
		`{"kind":"context","ticket_id":7,"context_label":"rules","link_type":"related","context_version":"v1"}`,
		`{"kind":"context","ticket_id":7,"context_label":"rules","link_type":"requires","context_version":"latest"}`,
	} {
		out, reqs, err := runCLI(t, replyJSON(201, row), "-p", "proj", "ticket", "link", "add", "7", "--context", "rules", "--version", "v1", "--type", "requires")
		if err == nil || !strings.Contains(err.Error(), "did not confirm") || len(reqs) != 1 || strings.Contains(out, "Link created") {
			t.Fatalf("err=%v out=%q requests=%v", err, out, reqs)
		}
	}
}

func TestLink4109JSON(t *testing.T) {
	row := `{"id":30,"kind":"context","ticket_id":7,"context_label":"rules","link_type":"requires","context_version":"latest"}`
	out, _, err := runCLI(t, replyJSON(201, row), "-p", "proj", "-o", "json", "ticket", "link", "add", "7", "--context", "rules", "--type", "requires")
	var got map[string]any
	if err != nil || json.Unmarshal([]byte(out), &got) != nil || got["context_version"] != "latest" || got["link_type"] != "requires" || got["ticket_id"] != float64(7) {
		t.Fatalf("err=%v out=%q", err, out)
	}
}
