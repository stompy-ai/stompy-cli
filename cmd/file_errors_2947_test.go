package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileRefusal2947(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(path, []byte("notes"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"list"}, {"get", "1"}, {"upload", path}, {"delete", "1", "--confirm"}} {
		t.Run(args[0], func(t *testing.T) {
			out, requests, err := runCLI(t, replyJSON(404, `{"detail":{"status":404,"code":"resource_not_found","message":"Project absent"}}`), append([]string{"-p", "demo", "file"}, args...)...)
			if len(requests) != 1 || out != "" || err == nil || err.Error() != "API error 404 [resource_not_found]: Project absent" {
				t.Fatalf("requests=%d stdout=%q err=%v", len(requests), out, err)
			}
		})
	}
	t.Run("plain detail", func(t *testing.T) {
		_, _, err := runCLI(t, replyJSON(403, `{"detail":"Owner only"}`), "-p", "demo", "file", "list")
		if err == nil || !strings.Contains(err.Error(), "Owner only") {
			t.Fatal(err)
		}
	})
}

func TestLinkIDs2947(t *testing.T) {
	t.Run("list", func(t *testing.T) {
		out := runLinkList(t, "7", `[{"id":1,"kind":"ticket","target_id":2,"source_id":7,"link_type":"related"},{"id":1,"kind":"context","context_label":"rules","link_type":"references"}]`, "table")
		for _, want := range []string{"ticket:1", "context:1"} {
			if !strings.Contains(out, want) {
				t.Errorf("want %s in %s", want, out)
			}
		}
	})
	for _, ref := range []string{"ticket:1", "context:1", "2"} {
		t.Run(ref, func(t *testing.T) {
			_, reqs, err := runCLI(t, replyJSON(204, ""), "-p", "demo", "ticket", "link", "remove", "7", ref)
			if err != nil || len(reqs) != 1 || reqs[0].method != "DELETE" || reqs[0].path != "/projects/demo/tickets/7/links/"+ref {
				t.Fatalf("%v %#v", err, reqs)
			}
		})
	}
	t.Run("invalid", func(t *testing.T) {
		_, reqs, err := runCLI(t, replyJSON(204, ""), "-p", "demo", "ticket", "link", "remove", "7", "other:1")
		if err == nil || len(reqs) != 0 {
			t.Fatal("invalid selector reached server")
		}
	})
}

func TestUnresolvedWiki2947(t *testing.T) {
	const links = `{"links":[{"topic":"todo","link_type":"relates_to","unresolved":true},{"topic":"ready","link_type":"relates_to"}],"cited_by":[]}`
	out, _, err := runCLI(t, replyJSON(200, links), "-p", "demo", "context", "links", "main")
	if err != nil || !strings.Contains(out, "todo (missing)") || !strings.Contains(out, "ready") || strings.Contains(out, "ready (missing)") {
		t.Fatalf("%v %s", err, out)
	}
}
