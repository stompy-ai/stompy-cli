package cmd

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTicket4179(t *testing.T) {
	for _, c := range []struct{ name, args, method, suffix, query, reply string }{
		{"preview", "delete 7", "DELETE", "", "confirm=false", `{"action":"preview","message":"retained","updated_at":1.123456789}`},
		{"confirm", "delete 7 --confirm --expected-updated-at 1.123456789", "DELETE", "", "confirm=true&expected_updated_at=1.123456789", `{"action":"deleted","ticket_id":7}`},
		{"history", "history 7 --offset 9 --limit 3", "GET", "/history", "limit=3&offset=9", `{"deleted":true,"history":[{"id":9007199254740993}],"next_offset":12}`},
		{"park", "move 7 --status parked --reason wait --revisit-by 2027-01-01", "POST", "/move", "", `{"id":7,"status":"parked"}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, r, e := runCLI(t, replyJSON(200, c.reply), append([]string{"-p", "proj", "-o", "json", "ticket"}, strings.Fields(c.args)...)...)
			if e != nil || len(r) != 1 || r[0].method != c.method || r[0].path != "/projects/proj/tickets/7"+c.suffix || r[0].query.Encode() != c.query {
				t.Fatalf("%v %+v", e, r)
			}
			if c.name == "park" {
				var b map[string]string
				if json.Unmarshal([]byte(r[0].body), &b) != nil || b["reason"] != "wait" || b["revisit_by"] != "2027-01-01" || b["status"] != "parked" {
					t.Fatal(r)
				}
				return
			}
			if !json.Valid([]byte(out)) || strings.Join(strings.Fields(out), "") != c.reply {
				t.Fatal(out)
			}
		})
	}
}
func TestTicket4179Refusal(t *testing.T) {
	out, r, e := runCLI(t, replyJSON(409, `{"detail":"stale"}`), "-p", "proj", "ticket", "delete", "7", "--confirm")
	if e == nil || len(r) != 1 || out != "" || !strings.Contains(e.Error(), "stale") {
		t.Fatal(e, r, out)
	}
}
