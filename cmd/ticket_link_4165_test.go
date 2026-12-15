package cmd

import (
	"strings"
	"testing"
)

func Test4165ReferencesRefusedForTicket(t *testing.T) {
	_, requests, err := runCLI(t, replyJSON(201, "{}"), "-p", "proj", "ticket", "link", "add", "7", "--target", "8", "--type", "references")
	if len(requests) != 0 || err == nil {
		t.Fatalf("requests=%v error=%v", requests, err)
	}
	for _, word := range []string{"INVALID_LINK_TYPE", "references", "blocks", "parent", "related", "duplicate"} {
		if !strings.Contains(err.Error(), word) {
			t.Errorf("missing %s in %v", word, err)
		}
	}
}

func Test4165NoSuccessForMismatchedTicketReceipt(t *testing.T) {
	for _, row := range []string{
		`{"source_id":7,"target_id":8,"link_type":"related"}`,
		`{"source_id":7,"target_id":8}`,
		`{"source_id":7,"target_id":9,"link_type":"blocks"}`,
	} {
		out, _, err := runCLI(t, replyJSON(201, row), "-p", "proj", "ticket", "link", "add", "7", "--target", "8", "--type", "blocks")
		if err == nil || strings.Contains(out, "Link created") {
			t.Fatalf("accepted %s: %q, %v", row, out, err)
		}
	}
}
