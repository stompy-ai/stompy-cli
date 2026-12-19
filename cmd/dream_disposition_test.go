package cmd

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

const receipt3513 = `{"receipt":{"disposition_id":"d1","topic_label":"policy","choice":"accept","actor_kind":"agent","extra":9007199254740993},"action":{"action_id":"a1","outcome":"applied"},"effects":{"status":"pending"},"replayed":true,"future":[null,false]}`

func decision3513(choice string, extra ...string) []string {
	return append([]string{"-p", "@alice/notes", "dream", "disposition",
		"--proposal-id", "af394281-412b-4574-b4b2-b6d6893752cf",
		"--corpus-generation", "37947082-c914-4efd-a3cb-ed06ea155212",
		"--topic-generation", "9007199254740993", "--revision", "7",
		"--material-hash", strings.Repeat("a", 64), "--choice", choice, "--operation-key", "review 7"}, extra...)
}

func Test3513BoundDispositionJSON(t *testing.T) {
	out, reqs, err := runCLI(t, replyJSON(200, receipt3513), decision3513("accept", "--apply-lifecycle", "parked", "--review-after-days", "0", "--reason", "check later", "-o", "json")...)
	if err != nil || len(reqs) != 1 {
		t.Fatalf("expected one decision: %v %+v", err, reqs)
	}
	r := reqs[0]
	if r.method != "POST" || r.path != "/projects/notes/dream/dispositions" || r.query.Encode() != "owner=alice" {
		t.Fatal(r)
	}
	var got map[string]any
	dec := json.NewDecoder(strings.NewReader(r.body))
	dec.UseNumber()
	want := map[string]any{"proposal_id": "af394281-412b-4574-b4b2-b6d6893752cf", "corpus_generation": "37947082-c914-4efd-a3cb-ed06ea155212", "topic_generation": json.Number("9007199254740993"), "revision": json.Number("7"), "material_hash": strings.Repeat("a", 64), "choice": "accept", "operation_key": "review 7", "reason": "check later", "apply_lifecycle": "parked", "review_after_days": json.Number("0")}
	if err := dec.Decode(&got); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("body %s: %v", r.body, err)
	}
	if strings.TrimSpace(out) != receipt3513 {
		t.Fatalf("changed JSON: %s", out)
	}
}

func Test3513DispositionSummary(t *testing.T) {
	out, _, err := runCLI(t, replyJSON(200, receipt3513), decision3513("accept", "--apply-lifecycle", "parked")...)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"d1", "a1", "policy", "agent", "accept", "applied", "pending", "replay"} {
		if !strings.Contains(out, field) {
			t.Errorf("missing %s in %q", field, out)
		}
	}
}

func Test3513RecordOnlyAndDefer(t *testing.T) {
	for _, choice := range []string{"accept", "keep", "dismiss", "defer"} {
		t.Run(choice, func(t *testing.T) {
			args := decision3513(choice)
			if choice == "defer" {
				args = append(args, "--defer-days", "3")
			}
			body := fmt.Sprintf(`{"receipt":{"disposition_id":"d2","choice":%q,"topic_label":"policy"},"action":{"action_id":"a2","outcome":"recorded"},"replayed":false}`, choice)
			out, reqs, err := runCLI(t, replyJSON(200, body), args...)
			if err != nil || len(reqs) != 1 || !strings.Contains(out, "recorded") || strings.Contains(out, "applied") {
				t.Fatalf("%v %q", err, out)
			}
			b := reqs[0].body
			if strings.Contains(b, "apply_lifecycle") || strings.Contains(b, "review_after_days") || strings.Contains(b, "reason") || strings.Contains(b, `"defer_days":3`) != (choice == "defer") {
				t.Fatal(b)
			}
		})
	}
}

func Test3513DispositionRefusals(t *testing.T) {
	for code, status := range map[string]int{"DISPOSITION_STALE": 409, "DISPOSITION_KEY_REUSED": 409, "DISPOSITION_NOT_FOUND": 404, "DISPOSITION_UNVERIFIABLE": 409, "DISPOSITION_PROJECT_REQUIRED": 422, "DISPOSITION_FORBIDDEN": 403, "DISPOSITION_ACTION_UNSUPPORTED": 422, "DISPOSITION_UNAVAILABLE": 503, "FUTURE_DECISION": 409} {
		t.Run(code, func(t *testing.T) {
			key, detail := "error_code", "Refresh this proposal"
			if status == 503 {
				key, detail = "code", "Decision unavailable; retry with the same operation_key"
			}
			body := fmt.Sprintf(`{%q:%q,"detail":%q,"extension":42}`, key, code, detail)
			for _, format := range []string{"table", "json"} {
				out, reqs, err := runCLI(t, replyJSON(status, body), decision3513("keep", "-o", format)...)
				if len(reqs) != 1 || err == nil || !strings.Contains(err.Error(), code) || !strings.Contains(err.Error(), detail) {
					t.Fatalf("expected %s and detail, got %v (%d requests)", code, err, len(reqs))
				}
				if format == "json" && strings.TrimSpace(out) != body || format == "table" && out != "" {
					t.Fatalf("%s: %q", format, out)
				}
			}
		})
	}
}

func Test3513InvalidIntentNeverPosts(t *testing.T) {
	for _, extra := range [][]string{{"--apply-lifecycle", "archived"}, {"--review-after-days", "0"}, {"--defer-days", "3"}, {"--operation-key", " "}, {"--topic-generation", "0"}, {"--material-hash", "bad"}, {"--revision", "-1"}, {"--choice", "other"}, {"--proposal-id", "bad"}} {
		_, reqs, err := runCLI(t, replyJSON(200, receipt3513), decision3513("keep", extra...)...)
		if err == nil || len(reqs) != 0 {
			t.Errorf("%v: err=%v requests=%v", extra, err, reqs)
		}
	}
}

func Test3513UnavailableExitAndJSON(t *testing.T) {
	const refusal = `{"code":"DISPOSITION_UNAVAILABLE","detail":"Retry with the same operation_key","extra":{"n":3}}`
	out, stderr, err := invoke2010(t, replyJSON(503, refusal), decision3513("accept")...)
	if err == nil || strings.TrimSpace(out) != refusal || !strings.Contains(stderr, "DISPOSITION_UNAVAILABLE") {
		t.Fatalf("exit %v stdout %q stderr %q", err, out, stderr)
	}
}

func Test3513NoReceiptNoSuccess(t *testing.T) {
	out, reqs, err := runCLI(t, replyJSON(200, `{}`), decision3513("keep")...)
	if err == nil || out != "" || len(reqs) != 1 || !strings.Contains(err.Error(), "same --operation-key") {
		t.Fatalf("%v %q %v", err, out, reqs)
	}
}
