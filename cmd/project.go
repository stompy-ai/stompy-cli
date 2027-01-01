package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/api"
	"github.com/stompy-ai/stompy-cli/internal/config"
	"github.com/stompy-ai/stompy-cli/internal/output"
)

var projectCmd = &cobra.Command{
	Use:   "project",
	Short: "Manage projects",
	Long:  "Manage projects.\n\nTo share a personal project, open it on the website and choose Share, or use REST.",
}

var projectCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new project",
	Args:  exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		purpose, err := createPurpose(cmd)
		if err != nil {
			return err
		}
		if shared, _ := cmd.Flags().GetBool("shared"); shared {
			return createSharedProject(args[0], purpose)
		}

		resp, err := apiClient.CreateProject(api.ProjectCreate{Name: args[0]})
		if err != nil {
			return err
		}
		fields := []output.KeyValue{
			{Key: "Name", Value: resp.Name},
			{Key: "Schema", Value: resp.SchemaName},
			{Key: "Created", Value: resp.CreatedAt.Local().Format("2006-01-02 15:04:05")},
		}

		// POST /projects has no description field (422 since STOMPY-3343):
		// a project's text is its KG purpose, set by the same PATCH
		// `project set-metadata` sends (STOMPY-3370).
		if purpose != "" {
			if _, err := apiClient.SetProjectMetadata(resp.Name, api.ProjectMetadataUpdate{Purpose: &purpose}); err != nil {
				return fmt.Errorf("project %q was created, but its purpose was not confirmed (check it before using `stompy project set-metadata %s --purpose ...`): %w",
					resp.Name, resp.Name, err)
			}
			fields = append(fields, output.KeyValue{Key: "Purpose", Value: purpose})
		}
		if printWire(resp.WireJSON()) {
			return nil
		}

		f := getFormatter()
		fmt.Print(f.FormatSingle(fields))
		return nil
	},
}

// createPurpose reads --purpose, or its deprecated alias --description.
func createPurpose(cmd *cobra.Command) (string, error) {
	purpose, _ := cmd.Flags().GetString("purpose")
	desc, _ := cmd.Flags().GetString("description")
	if purpose != "" && desc != "" && purpose != desc {
		return "", fmt.Errorf("--description is a deprecated alias of --purpose; pass only --purpose")
	}
	if purpose == "" {
		purpose = desc
	}
	return purpose, nil
}

// createSharedProject is `project create --shared` (REST POST /shared-projects,
// the team-project door MCP's project_create already reaches).
func createSharedProject(name, purpose string) error {
	if purpose != "" {
		return fmt.Errorf("--purpose/--description is not supported with --shared")
	}
	resp, err := apiClient.CreateSharedProject(name)
	if err != nil {
		return err
	}
	if printWire(resp.WireJSON()) {
		return nil
	}
	f := getFormatter()
	fmt.Print(f.FormatSingle([]output.KeyValue{
		{Key: "Name", Value: resp.Name},
		{Key: "Project ID", Value: resp.ProjectID},
		{Key: "Role", Value: resp.MyRole},
		{Key: "Shared", Value: fmt.Sprintf("%v", resp.IsShared)},
		{Key: "Created", Value: resp.CreatedAt.Local().Format("2006-01-02 15:04:05")},
	}))
	return nil
}

var projectListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all projects",
	RunE: func(cmd *cobra.Command, args []string) error {
		withStats, _ := cmd.Flags().GetBool("stats")

		resp, err := apiClient.ListProjects(withStats)
		if err != nil {
			return err
		}
		if printWire(resp.WireJSON()) {
			return nil
		}

		f := getFormatter()
		headers := []string{"NAME", "SCHEMA", "CREATED", "ROLE"}
		if withStats {
			headers = append(headers, "CONTEXTS", "SESSIONS", "FILES")
		}

		var rows [][]string
		for _, p := range resp.Projects {
			name := p.Name
			if p.Address != "" && p.Address != p.Name {
				name = p.Address
			}
			row := []string{
				name,
				p.SchemaName,
				p.CreatedAt.Local().Format("2006-01-02"),
				p.Role,
			}
			if withStats && p.Stats != nil {
				row = append(row,
					fmt.Sprintf("%d", p.Stats.ContextCount),
					formatCount(p.Stats.SessionCount),
					fmt.Sprintf("%d", p.Stats.FileCount),
				)
			}
			rows = append(rows, row)
		}

		fmt.Print(f.FormatTable(headers, rows))
		if isTableOutput() {
			fmt.Printf("\nTotal: %d projects\n", resp.Total)
		}
		return nil
	},
}

var projectInfoCmd = &cobra.Command{
	Use:   "info <name>",
	Short: "Show project details",
	Args:  exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		withStats, _ := cmd.Flags().GetBool("stats")

		resp, err := apiClient.GetProject(args[0], withStats)
		if err != nil {
			return err
		}
		if printWire(resp.WireJSON()) {
			return nil
		}

		f := getFormatter()
		fields := []output.KeyValue{
			{Key: "Name", Value: resp.Name},
			{Key: "Schema", Value: resp.SchemaName},
			{Key: "Created", Value: resp.CreatedAt.Local().Format("2006-01-02 15:04:05")},
			{Key: "Role", Value: resp.Role},
			{Key: "System", Value: fmt.Sprintf("%v", resp.IsSystem)},
		}
		if resp.Description != nil {
			fields = append(fields, output.KeyValue{Key: "Description", Value: *resp.Description})
		}
		// The detail route sends counts on every read; --stats adds storage (STOMPY-3473).
		if resp.Stats != nil {
			fields = append(fields,
				output.KeyValue{Key: "Contexts", Value: fmt.Sprintf("%d", resp.Stats.ContextCount)},
				output.KeyValue{Key: "Sessions", Value: formatCount(resp.Stats.SessionCount)},
				output.KeyValue{Key: "Files", Value: fmt.Sprintf("%d", resp.Stats.FileCount)},
			)
			if withStats {
				fields = append(fields,
					output.KeyValue{Key: "DB Storage", Value: formatStorage(resp.Stats.StorageBytesDB)},
					output.KeyValue{Key: "S3 Storage", Value: formatStorage(resp.Stats.StorageBytesS3)},
				)
			}
			if resp.Stats.LastActivity != nil {
				fields = append(fields, output.KeyValue{Key: "Last Activity", Value: resp.Stats.LastActivity.Local().Format("2006-01-02 15:04:05")})
			}
		}

		fmt.Print(f.FormatSingle(fields))
		return nil
	},
}

var projectDeleteCmd = &cobra.Command{
	Use:   "delete <name>",
	Short: "Delete a project",
	Args:  exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// The name first, as REST orders its gates: a blank name would send
		// DELETE /projects/ and answer a bare 405 (STOMPY-3168). Same sentence as REST.
		if strings.TrimSpace(args[0]) == "" {
			return errors.New("That is not a usable project name.")
		}
		confirm, _ := cmd.Flags().GetBool("confirm")
		if !confirm {
			return fmt.Errorf("must pass --confirm to delete project %q", args[0])
		}

		if err := apiClient.DeleteProject(args[0]); err != nil {
			return err
		}

		// DeleteProject returns 204 No Content — there is no API object to
		// pass through, so -o json gets a locally-built confirmation object
		// instead (STOMPY-1967 item 1).
		if !isTableOutput() {
			f := getFormatter()
			fmt.Print(f.FormatRaw(map[string]string{"name": args[0], "status": "deleted"}))
			return nil
		}

		fmt.Printf("Project %q deleted.\n", args[0])
		return nil
	},
}

var projectUseCmd = &cobra.Command{
	Use:   "use <name>",
	Short: "Set the default project",
	Args:  exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.SetValue("default_project", args[0]); err != nil {
			return fmt.Errorf("saving default project: %w", err)
		}
		if printJSON(map[string]string{"default_project": args[0]}) {
			return nil
		}
		fmt.Printf("Default project set to %q\n", args[0])
		return nil
	},
}

// ProjectBriefResponse is the MCP project_brief tool response.
type ProjectBriefResponse struct {
	Contradictions string `json:"contradictions,omitempty"`
	Project        string `json:"project"`
	Summary        string `json:"summary"`
	ContextCount   int    `json:"context_count"`
	TopTopics      []struct {
		Topic    string `json:"topic"`
		Priority string `json:"priority"`
	} `json:"top_topics,omitempty"`
	GeneratedAt string `json:"generated_at,omitempty"`
	Cached      bool   `json:"cached,omitempty"`
}

var projectBriefCmd = &cobra.Command{
	Use:   "brief [name]",
	Short: "Show LLM-synthesized project overview",
	Args:  maximumArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		project := ""
		if len(args) > 0 {
			project = args[0]
		} else {
			var err error
			project, err = getProject()
			if err != nil {
				return err
			}
		}

		refresh, _ := cmd.Flags().GetBool("refresh")
		mcpArgs := map[string]any{"project": project}
		if refresh {
			mcpArgs["refresh"] = true
		}

		var resp ProjectBriefResponse
		if getOutputFormat() == "json" {
			return printToolJSON("project_brief", mcpArgs)
		}
		if err := mcpClient.CallToolTyped("project_brief", mcpArgs, &resp); err != nil {
			var raw *api.NonJSONToolResult
			if errors.As(err, &raw) {
				return printToolText(raw) // server-rendered text; a refusal exits 1
			}
			return err
		}

		f := getFormatter()
		fields := []output.KeyValue{
			{Key: "Project", Value: resp.Project},
			{Key: "Contexts", Value: fmt.Sprintf("%d", resp.ContextCount)},
		}
		if resp.GeneratedAt != "" {
			fields = append(fields, output.KeyValue{Key: "Generated", Value: resp.GeneratedAt})
		}
		if resp.Cached {
			fields = append(fields, output.KeyValue{Key: "Source", Value: "cached"})
		}
		if resp.Contradictions != "" {
			fields = append(fields, output.KeyValue{Key: "Review", Value: resp.Contradictions})
		}
		fields = append(fields, output.KeyValue{Key: "Summary", Value: resp.Summary})

		if len(resp.TopTopics) > 0 && isTableOutput() {
			fmt.Print(f.FormatSingle(fields))
			fmt.Println()
			headers := []string{"TOPIC", "PRIORITY"}
			var rows [][]string
			for _, t := range resp.TopTopics {
				rows = append(rows, []string{t.Topic, t.Priority})
			}
			fmt.Print(f.FormatTable(headers, rows))
		} else {
			fmt.Print(f.FormatSingle(fields))
		}
		return nil
	},
}

func init() {
	projectCreateCmd.Flags().String("purpose", "", "What the project is for (its KG purpose, as set by `project set-metadata --purpose`)")
	projectCreateCmd.Flags().String("description", "", "Deprecated alias of --purpose")
	_ = projectCreateCmd.Flags().MarkDeprecated("description", "use --purpose")
	projectCreateCmd.Flags().Bool("shared", false, "Create a team (shared) project you can invite members to")
	projectListCmd.Flags().Bool("stats", false, "Include project statistics")
	projectInfoCmd.Flags().Bool("stats", false, "Include project statistics")
	projectDeleteCmd.Flags().Bool("confirm", false, "Confirm deletion (required)")
	projectBriefCmd.Flags().Bool("refresh", false, "Force regeneration of the brief")

	projectCmd.AddCommand(projectCreateCmd)
	projectCmd.AddCommand(projectListCmd)
	projectCmd.AddCommand(projectInfoCmd)
	projectCmd.AddCommand(projectDeleteCmd)
	projectCmd.AddCommand(projectUseCmd)
	projectCmd.AddCommand(projectBriefCmd)
	projectCmd.AddCommand(projectKeyCmd)
	rootCmd.AddCommand(projectCmd)
}

// formatStorage reads a nil size as "not shown": the server sizes only your
// own projects, and a null is not a zero (STOMPY-3500).
// formatCount prints a count the server may answer null for ("could not read",
// STOMPY-3816): unknown, never a confident 0.
func formatCount(n *int) string {
	if n == nil {
		return "unknown"
	}
	return fmt.Sprintf("%d", *n)
}

func formatStorage(b *int) string {
	if b == nil {
		return "not shown"
	}
	return formatBytes(*b)
}

func formatBytes(b int) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := unit, 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
