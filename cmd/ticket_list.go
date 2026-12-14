package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/output"
)

var ticketListCmd = &cobra.Command{
	Use:   "list",
	Short: "List tickets",
	RunE: func(cmd *cobra.Command, args []string) error {
		scope, aggregate, err := projectReadScope(cmd)
		if err != nil {
			return err
		}
		filters, err := projectListFilters(cmd, aggregate)
		if err != nil {
			return err
		}
		if aggregate {
			response, err := apiClient.ListTicketScope(scope, filters)
			if err != nil {
				return err
			}
			printProjectReads(response, false)
			return nil
		}
		project, err := getProject()
		if err != nil {
			return err
		}

		status, _ := cmd.Flags().GetString("status")
		ticketType, _ := cmd.Flags().GetString("type")
		priority, _ := cmd.Flags().GetString("priority")
		assignee, _ := cmd.Flags().GetString("assignee")
		limit, _ := cmd.Flags().GetInt("limit")
		offset, _ := cmd.Flags().GetInt("offset")

		resp, err := apiClient.ListTickets(project, status, ticketType, priority, assignee, limit, offset)
		if err != nil {
			return err
		}
		if getOutputFormat() == "json" {
			return printTicketListJSON(resp.WireJSON(), status)
		}

		f := getFormatter()
		colorize := isTableOutput()
		headers := []string{"ID", "TYPE", "STATUS", "PRIORITY", "TITLE", "ASSIGNEE", "LEASE"}
		var rows [][]string
		for _, t := range resp.Tickets {
			assignee := ""
			if t.Assignee != nil {
				assignee = *t.Assignee
			}
			tType, tStatus, tPriority := t.Type, t.Status, t.Priority
			if colorize {
				tType = output.ColorType(tType)
				tStatus = output.ColorStatus(tStatus)
				tPriority = output.ColorPriority(tPriority)
			}
			rows = append(rows, []string{
				fmt.Sprintf("%d", t.ID),
				tType,
				tStatus,
				tPriority,
				truncate(t.Title, 50),
				assignee,
				leaseDisplay(t),
			})
		}

		fmt.Print(f.FormatTable(headers, rows))
		if isTableOutput() {
			fmt.Printf("\nTotal: %d tickets\n", resp.Total)
		}
		return nil
	},
}
