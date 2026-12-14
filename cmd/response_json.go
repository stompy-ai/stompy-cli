package cmd

import (
	"bytes"
	"encoding/json"
)

// Only two views need to edit the wire object. Avoid converting unknown
// numbers to float64 when applying local filters.
func responseObject(raw json.RawMessage) (map[string]any, error) {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var obj map[string]any
	err := d.Decode(&obj)
	return obj, err
}

// STOMPY-3931: only public BugReportDTO fields may cross the CLI door.
// In particular an accidental user_email must never reach stdout.
func publicReport(report map[string]any) {
	for key := range report {
		switch key {
		case "id", "display_id", "title", "description", "severity", "status", "reporter_user_id",
			"project_name", "session_id", "steps_to_reproduce", "expected_behavior", "actual_behavior",
			"environment", "created_at", "updated_at", "occurrences":
		default:
			delete(report, key)
		}
	}
}

func printBugJSON(raw json.RawMessage, list bool) error {
	obj, err := responseObject(raw)
	if err != nil {
		return err
	}
	if list {
		reports, _ := obj["reports"].([]any)
		for _, item := range reports {
			report, _ := item.(map[string]any)
			publicReport(report)
		}
	} else {
		publicReport(obj)
	}
	printJSON(obj)
	return nil
}

// STOMPY-2526: older servers ignore the status filter. Keep the route's envelope
// and extension fields while applying the same selection as the table.
func printTicketListJSON(raw json.RawMessage, status string) error {
	if status == "" {
		printJSON(raw)
		return nil
	}
	obj, err := responseObject(raw)
	if err != nil {
		return err
	}

	if columns, ok := obj["columns"].([]any); ok {
		kept := columns[:0]
		var total int64
		for _, item := range columns {
			column, _ := item.(map[string]any)
			if column["status"] != status {
				continue
			}
			tickets, _ := column["tickets"].([]any)
			// Count includes tickets beyond the visible page.
			count := int64(len(tickets))
			if n, ok := column["count"].(json.Number); ok {
				count, err = n.Int64()
				if err != nil {
					return err
				}
			}
			total += count
			kept = append(kept, column)
		}
		if len(kept) != len(columns) {
			obj["columns"] = kept
			obj["total"] = total
		}
	} else if tickets, ok := obj["tickets"].([]any); ok {
		kept := tickets[:0]
		for _, item := range tickets {
			ticket, _ := item.(map[string]any)
			if ticket["status"] == status {
				kept = append(kept, ticket)
			}
		}
		if len(kept) != len(tickets) {
			obj["tickets"] = kept
			obj["total"] = len(kept)
		}
	}
	printJSON(obj)
	return nil
}
