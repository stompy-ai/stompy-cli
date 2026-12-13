package cmd

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestLockRecall2010(t *testing.T) {
	const canonical = "https://www.stompy.ai/@alice/proj/c/topic@1.0"
	out, _, err := invoke2010(t, replyJSON(201, `{"topic":"topic","version":"1.0","url":"`+canonical+`"}`), "context", "lock", "topic", "--content", "value")
	var ref struct{ URL string }
	if err != nil || json.Unmarshal([]byte(out), &ref) != nil || ref.URL != canonical {
		t.Fatalf("lock %q %v", out, err)
	}
	for _, address := range []string{ref.URL, "@alice/proj/c/topic@1.0", "https://staging.stompy.ai/@alice/proj/c/topic@1.0"} {
		t.Run(address, func(t *testing.T) {
			handler := func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/projects/proj/contexts/topic" || r.URL.Query().Get("owner") != "alice" || r.URL.Query().Get("version") != "1.0" {
					t.Errorf("wrong target %s %s", r.Method, r.URL)
				}
				replyJSON(200, `{"topic":"topic","content":"value","version":"1.0"}`)(w, r)
			}
			out, stderr, err := invoke2010(t, handler, "context", "recall", address)
			if err != nil || !strings.Contains(out, "value") || strings.Contains(stderr, "overrides") {
				t.Fatalf("recall %q %q %v", out, stderr, err)
			}
		})
	}
}

func TestLockURL2010Table(t *testing.T) {
	out, _, err := invoke2010(t, replyJSON(201, `{"topic":"topic","version":"1.0","url":"https://www.stompy.ai/@alice/proj/c/topic@1.0"}`), "-o", "table", "context", "lock", "topic", "--content", "value")
	if err != nil || !strings.Contains(out, "https://www.stompy.ai/@alice/proj/c/topic@1.0") {
		t.Fatalf("out=%q err=%v", out, err)
	}
}

func TestRecall2010Warnings(t *testing.T) {
	for _, tc := range []struct {
		flag string
		warn bool
	}{{"proj", false}, {"@alice/proj", false}, {"alice/proj", false}, {"@other/proj", true}, {"other", true}} {
		_, stderr, err := invoke2010(t, replyJSON(200, `{}`), "-p", tc.flag, "context", "recall", "@alice/proj/topic@1.0")
		if err != nil || strings.Contains(stderr, "overrides") != tc.warn {
			t.Errorf("%s: %v %q", tc.flag, err, stderr)
		}
	}
}

func TestRecall2010RejectForeignAndMalformed(t *testing.T) {
	for _, ref := range []string{"https://example.org/@alice/proj/c/topic@1.0", "https://www.stompy.ai/@alice/proj/c/a%2Fb@1.0", "https://www.stompy.ai/@alice/proj/t/1", "https://www.stompy.ai/@alice/proj/c/..", "https://www.stompy.ai/@alice/proj/c/topic@"} {
		_, _, err := invoke2010(t, func(w http.ResponseWriter, r *http.Request) { t.Errorf("unexpected request %s", r.URL) }, "context", "recall", ref)
		if err == nil {
			t.Errorf("accepted %s", ref)
		}
	}
}

func TestRecall2010Suggestions(t *testing.T) {
	for _, format := range []string{"table", "json"} {
		out, stderr, err := invoke2010(t, replyJSON(404, `{"detail":"not found","did_you_mean":[{"topic":"project_overview","similarity":0.93,"priority":"important","lifecycle":"active"}]}`), "-o", format, "context", "recall", "project_overveiw")
		if err == nil || !strings.Contains(stderr, "project_overview") {
			t.Errorf("%s: stderr=%q err=%v", format, stderr, err)
		}
		if format == "json" && (!json.Valid([]byte(out)) || !strings.Contains(out, "did_you_mean") || !strings.Contains(out, "0.93")) {
			t.Errorf("missing JSON error %q", out)
		}
	}
}

func TestJSON2010MCP(t *testing.T) {
	for _, text := range []string{"results[1,]{topic,version,found}:\n  a,\"1.0\",true", `{"results":[{"topic":"a","version":"1.0","found":true}]}`} {
		out, stderr, err := invoke2010(t, replyMCPText(text), "context", "batch", "a", "--preview")
		var got struct {
			Results []struct {
				Topic, Version string
				Found          bool
			}
		}
		if err != nil || json.Unmarshal([]byte(out), &got) != nil || len(got.Results) != 1 || got.Results[0].Topic != "a" || got.Results[0].Version != "1.0" || !got.Results[0].Found {
			t.Errorf("result %q %q %v", out, stderr, err)
		}
	}
}

func TestJSON2010Refusal(t *testing.T) {
	for _, text := range []string{"success: false\nerror: UNKNOWN_PROJECT\nmessage: missing", `{"error":"UNKNOWN_PROJECT","message":"missing"}`} {
		out, stderr, err := invoke2010(t, replyMCPText(text), "context", "explore")
		if err == nil || !strings.Contains(stderr, "UNKNOWN_PROJECT") || out != "" {
			t.Fatalf("refusal %q %q %v", out, stderr, err)
		}
	}
}
