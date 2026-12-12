package cmd

import (
	"encoding/json"
	"strings"
	"testing"
)

// STOMPY-4100: `context lock` and `context update` carry --volatility to the
// REST body the server reads, omit it when unset (so the server inherits the
// previous version's class), and `context recall` shows a declared class.

func lockedBody(t *testing.T, args ...string) map[string]any {
	t.Helper()
	reply := replyJSON(201, `{"id":1,"topic":"t","version":"1.0","priority":"reference","tags":[],"access_count":0}`)
	_, reqs, err := runCLI(t, reply, args...)
	if err != nil {
		t.Fatal(err)
	}
	if len(reqs) != 1 {
		t.Fatalf("requests=%v", reqs)
	}
	body := map[string]any{}
	if err := json.Unmarshal([]byte(reqs[0].body), &body); err != nil {
		t.Fatalf("body %q: %v", reqs[0].body, err)
	}
	return body
}

func TestVolatility4100_LockSendsTheDeclaredClass(t *testing.T) {
	body := lockedBody(t, "-p", "proj", "-o", "json", "context", "lock", "t", "--content", "x",
		"--volatility", "durable")
	if body["volatility"] != "durable" {
		t.Fatalf("body=%v", body)
	}
}

func TestVolatility4100_UnsetFlagOmitsTheKeySoTheServerInherits(t *testing.T) {
	body := lockedBody(t, "-p", "proj", "-o", "json", "context", "lock", "t", "--content", "x")
	if _, ok := body["volatility"]; ok {
		t.Fatalf("body=%v", body)
	}
}

func TestVolatility4100_UpdateSendsTheDeclaredClass(t *testing.T) {
	body := lockedBody(t, "-p", "proj", "-o", "json", "context", "update", "t", "--content", "x",
		"--volatility", "permanent")
	if body["volatility"] != "permanent" {
		t.Fatalf("body=%v", body)
	}
}

func TestVolatility4100_RecallShowsADeclaredClass(t *testing.T) {
	reply := replyJSON(200, `{"id":1,"topic":"t","version":"1.1","priority":"reference","tags":[],`+
		`"access_count":0,"content":"Keep audit logs 7 years.","volatility":"permanent"}`)
	out, _, err := runCLI(t, reply, "-p", "proj", "context", "recall", "t")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "permanent") {
		t.Fatalf("recall output does not show the class:\n%s", out)
	}
}
