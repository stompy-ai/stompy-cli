package cmd

import (
	"strings"
	"testing"
)

func TestPossibleQuestion4439(t *testing.T) {
	const pair = `{"id":"abc","status":"pending","confidence":1,"prompt":"Possible contradiction. Where?","item_a":{"topic":"garden","answer":"Inside","excerpt":"go inside","saved_at":1700000000,"newer":true},"item_b":{"topic":"trip","answer":"Outside","excerpt":"go out"},"choices":[{"label":"keep this one","resolution":"keep_a","archives":"b"},{"label":"keep the other","resolution":"keep_b","archives":"a"},{"label":"keep both, no contradiction","resolution":"dismiss"},{"label":"decide later","resolution":null}]}`
	for _, command := range []string{"conflict list", "conflict get abc", "context recall trip"} {
		t.Run(command, func(t *testing.T) {
			body := pair
			want := []string{"Possible contradiction. Where?", "garden", "Inside", "go inside", "trip", "Outside", "go out", "2023-11", "newer", "keep this one", "keep the other", "keep both, no contradiction", "decide later", "--resolution dismiss"}
			if command == "conflict list" {
				body = `{"conflicts":[` + pair + `],"total":1}`
			}
			if command == "context recall trip" {
				body = `{"content":"go out","contradiction":"Possible contradiction with garden: Where? Here: Outside. There: Inside."}`
				want = []string{"go out", "Possible contradiction with garden", "There: Inside."}
			}
			out, stderr, err := invoke2010(t, replyJSON(200, body), append([]string{"-o", "table"}, strings.Fields(command)...)...)
			if err != nil || strings.Contains(out, "1.00") {
				t.Fatalf("%v %s %s", err, stderr, out)
			}
			for _, word := range want {
				if !strings.Contains(out, word) {
					t.Errorf("missing %s in %s", word, out)
					break
				}
			}
		})
	}
}

func TestListQuestionAndBothAnswers4439(t *testing.T) {
	body := `{"conflicts":[{"id":"abc","status":"pending","question":"Which gate?","item_a":{"topic":"garden","answer":"East"},"item_b":{"topic":"trip","answer":"West"}}],"total":1}`
	out, stderr, err := invoke2010(t, replyJSON(200, body), "-o", "table", "conflict", "list")
	if err != nil || !strings.Contains(out, "Which gate?") || !strings.Contains(out, "East") || !strings.Contains(out, "West") {
		t.Fatalf("%v %s %s", err, stderr, out)
	}
}
