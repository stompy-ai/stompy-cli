package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/api"
	"github.com/stompy-ai/stompy-cli/internal/output"
)

var conflictCmd = &cobra.Command{
	Use:   "conflict",
	Short: "Manage conflicts between contexts",
}

// validConflictStatuses is the server's actual conflict-status vocabulary
// since the 1767 A-train (STOMPY-1814 — the CLI's old documented
// vocabulary, unresolved/resolved/dismissed, had drifted from this and
// silently matched zero rows instead of erroring).
var validConflictStatuses = map[string]bool{
	"pending":       true,
	"user_resolved": true,
	"auto_resolved": true,
	"dismissed":     true,
}

func validateConflictStatus(status string) error {
	if status == "" || validConflictStatuses[strings.ToLower(status)] {
		return nil
	}
	return fmt.Errorf(
		"invalid status %q: must be one of pending, user_resolved, auto_resolved, dismissed",
		status,
	)
}

func showScan(scan *api.FullScan) {
	if scan == nil || scan.Status == "unsupported" {
		return
	}
	if scan.Status == "not_requested" {
		fmt.Println("No full scan on record.")
		return
	}
	line := "Full scan " + scan.Status
	if scan.FinishedAt != "" {
		line += " at " + scan.FinishedAt
	} else if scan.Status == "queued" && scan.QueuedAt != "" {
		line += " at " + scan.QueuedAt
	} else if scan.QueuedAt != "" {
		line += " (queued " + scan.QueuedAt + ")"
	}
	if scan.NotesChecked != nil && scan.NotesTotal != nil {
		line += fmt.Sprintf(" — %d of %d notes checked", *scan.NotesChecked, *scan.NotesTotal)
	} else if scan.NotesScanned != nil {
		line += fmt.Sprintf(" — %d notes scanned", *scan.NotesScanned)
	}
	if scan.Reason != "" {
		line += " (" + strings.ReplaceAll(scan.Reason, "_", " ") + ")"
	}
	fmt.Println(line)
}

var conflictListCmd = &cobra.Command{
	Use:   "list",
	Short: "List detected conflicts",
	RunE: func(cmd *cobra.Command, args []string) error {
		project, err := getProject()
		if err != nil {
			return err
		}

		status, _ := cmd.Flags().GetString("status")
		limit, _ := cmd.Flags().GetInt("limit")
		offset, _ := cmd.Flags().GetInt("offset")

		if err := validateConflictStatus(status); err != nil {
			return err
		}

		resp, err := apiClient.ListConflicts(project, status, limit, offset)
		if err != nil {
			return err
		}
		if printWire(resp.WireJSON()) {
			return nil
		}

		showScan(resp.Scan)
		if resp.Total == 0 && resp.Scan != nil && resp.Scan.Status != "completed" && resp.Scan.Status != "unsupported" {
			return nil
		}
		f := getFormatter()
		for _, c := range resp.Conflicts {
			fmt.Print(f.FormatSingle(reviewFields(c)))
		}
		if isTableOutput() {
			fmt.Printf("\nTotal: %d possible contradictions (%d pending, %d resolved)\n", resp.Total, resp.PendingCount, resp.ResolvedCount)
		}
		return nil
	},
}

var conflictGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Show conflict details",
	Args:  exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		project, err := getProject()
		if err != nil {
			return err
		}

		resp, err := apiClient.GetConflict(project, args[0])
		if err != nil {
			return err
		}
		if printWire(resp.WireJSON()) {
			return nil
		}

		f := getFormatter()
		fields := reviewFields(*resp)
		if resp.CreatedAt != nil {
			fields = append(fields, output.KeyValue{Key: "Created", Value: formatTimestamp(*resp.CreatedAt)})
		}
		if resp.Resolution != nil {
			fields = append(fields, output.KeyValue{Key: "Resolution", Value: *resp.Resolution})
		}
		if resp.ResolutionNotes != nil {
			fields = append(fields, output.KeyValue{Key: "Resolution Notes", Value: *resp.ResolutionNotes})
		}
		if resp.ResolvedAt != nil {
			fields = append(fields, output.KeyValue{Key: "Resolved At", Value: formatTimestamp(*resp.ResolvedAt)})
		}

		fmt.Print(f.FormatSingle(fields))
		return nil
	},
}

var conflictDetectCmd = &cobra.Command{
	Use:   "detect",
	Short: "Trigger conflict detection",
	Long: "Trigger conflict detection. Incomplete scans show their reason and progress and exit 1. " +
		"Use -o json to preserve the full server result (including on exit 1). " +
		"Completed and queued scans exit 0.",
	RunE: func(cmd *cobra.Command, args []string) error {
		project, err := getProject()
		if err != nil {
			return err
		}

		scope, _ := cmd.Flags().GetString("scope")
		req := api.ConflictDetectRequest{Scope: scope}

		resp, queued, err := apiClient.DetectConflicts(project, req)
		if err != nil {
			return err
		}

		return printConflictDetection(resp, queued)
	},
}

var conflictResolveCmd = &cobra.Command{
	Use:   "resolve <id>",
	Short: "Resolve a conflict",
	Args:  exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		project, err := getProject()
		if err != nil {
			return err
		}

		resolution, _ := cmd.Flags().GetString("resolution")
		if resolution == "" {
			return fmt.Errorf("--resolution is required (dismiss, keep_a, keep_b, merge)")
		}

		valid := map[string]bool{"dismiss": true, "keep_a": true, "keep_b": true, "merge": true}
		if !valid[strings.ToLower(resolution)] {
			return fmt.Errorf("invalid resolution %q: must be one of dismiss, keep_a, keep_b, merge", resolution)
		}

		req := api.ConflictResolveRequest{Resolution: resolution}
		resp, err := apiClient.ResolveConflict(project, args[0], req)
		if err != nil {
			return err
		}

		if printTypedReceipt(resp) {
			return nil
		}
		fmt.Print(resolveSummary(resp, project))
		return nil
	},
}

// resolveSummary is what `conflict resolve` prints. keep_a / keep_b ARCHIVE
// the rejected side's topic server-side (STOMPY-2663), so the summary names it
// and the one-line undo — a bare "resolved" would hide that a context just
// left recall. dismiss and merge print exactly the line they always did.
//
// The undo is the CLI's OWN command, never the server's `undo` string: that
// text is worded for the door that asked (MCP set_lifecycle, REST route), and
// one string cannot be right for every door.
func resolveSummary(resp *api.ConflictResponse, project string) string {
	line := fmt.Sprintf("%s Conflict %s resolved (%s)\n", output.Success("✓"), resp.ID, resp.Status)
	a := resp.ArchivedContext
	if a == nil {
		return line
	}
	if !a.Archived {
		return line + fmt.Sprintf("  nothing archived (%s)\n", a.Reason)
	}
	undo := fmt.Sprintf("stompy context lifecycle %s -p %s --state active", a.Topic, project)
	return line + fmt.Sprintf("  archived %s v%s (kept %s); undo: %s\n", a.Topic, a.Version, a.KeptTopic, undo)
}

func init() {
	conflictListCmd.Flags().String("status", "", "Filter by status (pending, auto_resolved, user_resolved, dismissed)")
	conflictListCmd.Flags().Int("limit", 0, "Limit results")
	conflictListCmd.Flags().Int("offset", 0, "Offset for pagination")

	conflictDetectCmd.Flags().String("scope", "", "Detection scope (all, recent)")

	conflictResolveCmd.Flags().String("resolution", "", "Resolution (required): keep_a / keep_b keep that side and ARCHIVE the other side's topic (undo: stompy context lifecycle <topic> --state active); dismiss = not a conflict, merge: nothing is archived")

	conflictCmd.AddCommand(conflictListCmd)
	conflictCmd.AddCommand(conflictGetCmd)
	conflictCmd.AddCommand(conflictDetectCmd)
	conflictCmd.AddCommand(conflictResolveCmd)
	rootCmd.AddCommand(conflictCmd)
}

// Keep the two answers next to their sources. The numeric field is model
// agreement, so displaying it as certainty would be misleading.
func reviewFields(c api.ConflictResponse) []output.KeyValue {
	prompt := c.Prompt
	if prompt == "" {
		prompt = c.Question
	}
	if prompt == "" && (c.Status == "pending" || c.Status == "") {
		prompt = "Possible contradiction. Do these notes agree?"
	}
	var fields []output.KeyValue
	if prompt != "" {
		fields = append(fields, output.KeyValue{Key: "Review", Value: prompt})
	}
	for i, side := range []api.ConflictItem{c.ItemA, c.ItemB} {
		topic := side.Topic
		if topic == "" {
			topic = fmt.Sprintf("%s #%d", side.ItemType, side.ItemID)
		}
		if side.Newer {
			topic += " (newer)"
		}
		if side.Archived {
			topic += " (archived)"
		}
		if side.Stale {
			topic += " (no longer available)"
		} else if side.Changed {
			topic += " (changed since)"
		}
		if side.SavedAt != nil {
			topic += " · saved " + formatTimestamp(*side.SavedAt)
		}
		fields = append(fields, output.KeyValue{Key: []string{"A", "B"}[i], Value: topic})
		if side.Answer != "" {
			fields = append(fields, output.KeyValue{Key: "Answer", Value: side.Answer})
		}
		if side.Excerpt != "" {
			fields = append(fields, output.KeyValue{Key: "Source", Value: side.Excerpt})
		}
	}
	fields = append(fields, output.KeyValue{Key: "ID", Value: c.ID}, output.KeyValue{Key: "Status", Value: c.Status})
	for _, choice := range c.Choices {
		action := "leave pending"
		if choice.Resolution != "" {
			action = "--resolution " + choice.Resolution
			if choice.Archives != "" {
				action += " (archives " + strings.ToUpper(choice.Archives) + ")"
			}
		}
		fields = append(fields, output.KeyValue{Key: choice.Label, Value: action})
	}
	return fields
}
