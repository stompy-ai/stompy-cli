package cmd

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func init() {
	del := &cobra.Command{Use: "delete <id>", Short: "Preview ticket deletion. Use --confirm to delete and retain an audit snapshot", Args: exactArgs(1), RunE: runTicketAudit}
	del.Flags().Bool("confirm", false, "Delete the ticket, terminate any lease and remove its links")
	del.Flags().Float64("expected-updated-at", 0, "Require this updated_at value from the preview")
	history := &cobra.Command{Use: "history <id>", Short: "Read live or deleted ticket history as owner or project admin", Args: exactArgs(1), RunE: runTicketAudit}
	history.Flags().Int("limit", 50, "Rows per collection (1–200)")
	history.Flags().Int("offset", 0, "Rows to skip in each collection")
	ticketCmd.AddCommand(del, history)
}

func runTicketAudit(cmd *cobra.Command, args []string) error {
	project, err := getProject()
	if err != nil {
		return err
	}
	id, err := strconv.Atoi(args[0])
	if err != nil || id <= 0 {
		return fmt.Errorf("ticket ID must be a positive integer")
	}
	var result json.RawMessage
	if cmd.Name() == "history" {
		limit, _ := cmd.Flags().GetInt("limit")
		offset, _ := cmd.Flags().GetInt("offset")
		result, err = apiClient.TicketHistory(project, id, limit, offset)
	} else {
		confirm, _ := cmd.Flags().GetBool("confirm")
		var expected *float64
		if cmd.Flags().Changed("expected-updated-at") {
			v, _ := cmd.Flags().GetFloat64("expected-updated-at")
			expected = &v
		}
		result, err = apiClient.DeleteTicket(project, id, confirm, expected)
	}
	if err != nil {
		return err
	}
	if len(result) == 0 {
		return fmt.Errorf("empty ticket response")
	}
	if !isTableOutput() {
		if printJSON(result) {
			return nil
		}
		var body any
		if err := json.Unmarshal(result, &body); err != nil {
			return err
		}
		fmt.Print(getFormatter().FormatRaw(body))
		return nil
	}
	// Keep the entire receipt including nested audit rows and exact timestamps.
	formatted, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(formatted))
	return nil
}
