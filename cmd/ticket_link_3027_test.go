package cmd

import (
	"encoding/json"
	"strings"
	"testing"
)

func Test3027LinkAliases(t *testing.T) {
	for _, tc := range []struct{ flag, value, receipt string }{
		{"--target", "8", `{"id":1,"kind":"ticket","source_id":7,"target_id":8,"link_type":"related"}`},
		{"--context", "rules", `{"id":1,"kind":"context","ticket_id":7,"context_label":"rules","context_version":"latest","link_type":"related"}`},
	} {
		for _, spelling := range []string{"relates_to", "related"} {
			t.Run(tc.flag+"/"+spelling, func(t *testing.T) {
				_, reqs, err := runCLI(t, replyJSON(201, tc.receipt), "-p", "demo", "ticket", "link", "add", "7", tc.flag, tc.value, "--type", spelling)
				if err != nil || len(reqs) != 1 {
					t.Fatalf("%v %#v", err, reqs)
				}
				var body map[string]any
				if json.Unmarshal([]byte(reqs[0].body), &body) != nil || body["link_type"] != "related" {
					t.Fatal(reqs[0].body)
				}
			})
		}
	}
}
func Test3027LinkHelp(t *testing.T) {
	for _, tc := range []struct {
		name, help string
		want       []string
	}{
		{"add", ticketLinkAddCmd.Flags().Lookup("type").Usage, []string{"related", "relates_to", "requires", "blocks"}},
		{"list", ticketLinkListCmd.Long, []string{"ticket:N", "context:N"}},
		{"remove", ticketLinkRemoveCmd.Example, []string{"remove 7 ticket:1", "remove 7 context:1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, word := range tc.want {
				if !strings.Contains(tc.help, word) {
					t.Errorf("want %q in %q", word, tc.help)
				}
			}
		})
	}
}
