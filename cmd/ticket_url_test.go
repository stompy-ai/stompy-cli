package cmd

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
)

func Test4283PasteTicketReceipt(t *testing.T) {
	for _, tc := range []struct{ name, link, owner string }{
		{"canonical", "https://www.stompy.ai/@alice/demo/t/DEMO-2", "alice"},
		{"numeric", "https://staging.stompy.ai/@alice/demo/t/2", "alice"},
		{"legacy", "https://stompy.ai/dashboard/projects/demo/tickets/DEMO-2", ""},
		{"legacyHome", "https://www.stompy.ai/dashboard/projects/demo/tickets/2?home=alice", "alice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := replyJSON(200, `{"id":2,"title":"readback","url":"`+tc.link+`","display_id":"DEMO-2"}`)
			raw, _, err := runCLI(t, h, "-o", "json", "-p", "demo", "ticket", "get", "2")
			var receipt struct{ URL string }
			if err != nil || json.Unmarshal([]byte(raw), &receipt) != nil || receipt.URL == "" {
				t.Fatalf("%v %s", err, raw)
			}
			out, requests, err := runCLI(t, h, "ticket", "get", receipt.URL)
			if err != nil || len(requests) == 0 || !strings.Contains(out, "readback") {
				t.Fatalf("%v %s", err, out)
			}
			for _, r := range requests {
				if r.path != "/projects/demo/tickets/2" || r.query.Get("owner") != tc.owner {
					t.Fatal(r)
				}
			}
		})
	}
}

func Test4283RefuseBeforeWrite(t *testing.T) {
	for _, ref := range []string{"https://foreign.invalid/@alice/demo/t/DEMO-2", "https://www.stompy.ai/@bob/other/t/2", "https://www.stompy.ai/@alice/demo%2Fother/t/2", "https://www.stompy.ai/@alice/demo/t/2/more"} {
		_, reqs, err := runCLI(t, replyJSON(200, `{"id":2,"display_id":"DEMO-2"}`), "-p", "alice/demo", "ticket", "close", ref)
		if err == nil || len(reqs) != 0 {
			t.Errorf("%s reached server: %v", ref, reqs)
		}
	}
}

func Test4283OwnerOnEveryDoor(t *testing.T) {
	const base = "https://www.stompy.ai/@alice/demo/t/"
	cases := []struct {
		name               string
		args               []string
		method, path, body string
	}{
		{"archive", []string{"archive", base + "2"}, "POST", "/2/archive", `{"ticket":{"id":2},"status":"archived"}`},
		{"batch", []string{"batch-archive", base + "2," + base + "3"}, "POST", "/batch/archive", `{}`},
		{"history", []string{"history", base + "2"}, "GET", "/2/history", `{}`},
		{"claim", []string{"claim", base + "2", "--agent-label", "agent"}, "POST", "/2/claim", `{"ticket":{"id":2},"status":"claimed"}`},
		{"link", []string{"link", "add", base + "2", "--target", base + "3", "--type", "related"}, "POST", "/2/links", `{"source_id":2,"target_id":3,"link_type":"related"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, reqs, err := runCLI(t, replyJSON(200, tc.body), append([]string{"-o", "json", "ticket"}, tc.args...)...)
			if err != nil || len(reqs) != 1 || reqs[0].method != tc.method || reqs[0].path != "/projects/demo/tickets"+tc.path || reqs[0].query.Get("owner") != "alice" {
				t.Fatalf("%v %v", err, reqs)
			}
		})
	}
}

func Test4283MixedOwnersNeverWrite(t *testing.T) {
	a, b := "https://www.stompy.ai/@alice/demo/t/1", "https://www.stompy.ai/@bob/demo/t/2"
	for _, args := range [][]string{{"ticket", "batch-archive", a + "," + b, "--confirm"}, {"ticket", "link", "add", a, "--target", b}} {
		_, reqs, err := runCLI(t, replyJSON(422, `{"detail":"project mismatch"}`), args...)
		if err == nil || !strings.Contains(err.Error(), "alice/demo") || !strings.Contains(err.Error(), "bob/demo") || len(reqs) != 1 || reqs[0].method != "GET" {
			t.Errorf("%v %v", err, reqs)
		}
	}
}

func Test4327ServerChecksTicketAlias(t *testing.T) {
	for _, tc := range []struct{ name, flag, owner, ref string }{
		{"bare", "winter", "alice", "2"},
		{"qualified", "@alice/winter", "alice", "OLD-2"},
		{"owner-alias", "@ally/summer", "ally", "2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			link := "https://www.stompy.ai/@alice/summer/t/" + tc.ref
			_, reqs, err := runCLI(t, replyJSON(200, `{"id":2,"title":"edited","display_id":"OLD-2"}`), "-p", tc.flag, "ticket", "update", link, "--title", "edited")
			if err != nil || len(reqs) != 2 {
				t.Fatalf("%v %v", err, reqs)
			}
			root := "/projects/" + strings.TrimPrefix(tc.flag, "@"+tc.owner+"/") + "/tickets/"
			if reqs[0].method != "GET" || reqs[0].path != root+url.PathEscape(link) || reqs[1].method != "PUT" || reqs[1].path != root+"2" {
				t.Fatal(reqs)
			}
			for _, r := range reqs {
				if r.query.Get("owner") != tc.owner {
					t.Fatal(r)
				}
			}
		})
	}
}

func Test4327RefusedOrWrongTicketNeverWrites(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
	}{{422, `{"detail":"project mismatch"}`}, {404, `{"detail":"Ticket not found"}`}, {200, `{"id":3}`}} {
		_, reqs, err := runCLI(t, replyJSON(tc.status, tc.body), "-p", "alice/demo", "ticket", "close", "https://www.stompy.ai/@alice/other/t/2")
		if err == nil || len(reqs) != 1 || reqs[0].method != "GET" {
			t.Fatalf("%v %v", err, reqs)
		}
	}
}

func Test4327GetOldLinkInCurrentProject(t *testing.T) {
	link := "https://stompy.ai/dashboard/projects/summer/tickets/2?home=alice"
	out, reqs, err := runCLI(t, replyJSON(200, `{"id":2,"title":"readback"}`), "-p", "winter", "ticket", "get", link+"&extra=discard#fragment")
	if err != nil || len(reqs) == 0 || reqs[0].path != "/projects/winter/tickets/"+url.PathEscape(link) || !strings.Contains(out, "readback") {
		t.Fatalf("%v %v %s", err, reqs, out)
	}
}
