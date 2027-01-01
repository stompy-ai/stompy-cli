package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/output"
)

var fileCmd = &cobra.Command{
	Use:   "file",
	Short: "Manage uploaded files and documents",
}

var fileUploadCmd = &cobra.Command{
	Use:   "upload <path>",
	Short: "Upload a document",
	Args:  exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		project, err := getProject()
		if err != nil {
			return err
		}

		label, _ := cmd.Flags().GetString("label")

		resp, err := apiClient.UploadFile(project, args[0], label)
		if err != nil {
			return err
		}
		if printWire(resp.WireJSON()) {
			return nil
		}

		fields := []output.KeyValue{
			{Key: "ID", Value: fmt.Sprintf("%d", resp.ID)},
			{Key: "Title", Value: resp.Title},
			{Key: "Size", Value: formatBytes(resp.Metadata.SizeBytes)},
			{Key: "Status", Value: fileStatus(resp.DisplayStatus, resp.ProcessingStatus)},
		}
		// STOMPY-3125: the ID/Title of a duplicate are the EXISTING file's; say so.
		if resp.IsDuplicate {
			fields = append(fields, output.KeyValue{Key: "Duplicate", Value: resp.Message})
		} else if resp.Message != "" && resp.Message != "File uploaded successfully" {
			fields = append(fields, output.KeyValue{Key: "Message", Value: resp.Message})
		}
		if resp.ReplacedFileID != nil {
			fields = append(fields, output.KeyValue{Key: "Replaced", Value: fmt.Sprintf("file %d", *resp.ReplacedFileID)})
		}
		fmt.Print(getFormatter().FormatSingle(fields))
		fileHint(resp.ID, resp.CanRetry, resp.Notice)
		return nil
	},
}

var fileListCmd = &cobra.Command{
	Use:   "list",
	Short: "List uploaded documents",
	RunE: func(cmd *cobra.Command, args []string) error {
		project, err := getProject()
		if err != nil {
			return err
		}

		search, _ := cmd.Flags().GetString("search")
		limit, _ := cmd.Flags().GetInt("limit")
		offset, _ := cmd.Flags().GetInt("offset")

		resp, err := apiClient.ListFiles(project, search, limit, offset)
		if err != nil {
			return err
		}
		if printWire(resp.WireJSON()) {
			return nil
		}

		f := getFormatter()
		headers := []string{"ID", "TITLE", "TYPE", "STATUS", "SIZE", "UPLOADED"}
		var rows [][]string
		for _, file := range resp.Documents {
			rows = append(rows, []string{
				fmt.Sprintf("%d", file.ID),
				file.Title,
				file.FileType,
				fileStatus(file.DisplayStatus, file.ProcessingStatus),
				formatBytes(file.SizeBytes),
				file.UploadedAt.Local().Format("2006-01-02"),
			})
		}

		fmt.Print(f.FormatTable(headers, rows))
		for _, file := range resp.Documents {
			if file.CanRetry {
				fmt.Printf("Try again with stompy file retry %d\n", file.ID)
			}
			if file.Notice != "" {
				fmt.Println(file.Notice)
			}
			if file.ProgressDetail != "" {
				fmt.Printf("File %d: %s\n", file.ID, file.ProgressDetail)
			}
		}
		if isTableOutput() {
			fmt.Printf("\nTotal: %d files\n", resp.Total)
		}
		return nil
	},
}

var fileGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Show file details",
	Args:  exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		project, err := getProject()
		if err != nil {
			return err
		}

		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid file ID: %s", args[0])
		}

		resp, err := apiClient.GetFile(project, id)
		if err != nil {
			return err
		}
		if printWire(resp.WireJSON()) {
			return nil
		}

		f := getFormatter()
		fields := []output.KeyValue{
			{Key: "ID", Value: fmt.Sprintf("%d", resp.ID)},
			{Key: "Title", Value: resp.Title},
			{Key: "Type", Value: resp.FileType},
			{Key: "MIME Type", Value: resp.MimeType},
			{Key: "Size", Value: formatBytes(resp.SizeBytes)},
			{Key: "Status", Value: fileStatus(resp.DisplayStatus, resp.ProcessingStatus)},
			{Key: "Uploaded", Value: resp.UploadedAt.Local().Format("2006-01-02 15:04:05")},
		}
		if resp.ProgressDetail != "" {
			fields = append(fields, output.KeyValue{Key: "Progress detail", Value: resp.ProgressDetail})
		}
		if resp.AIDescription != nil && *resp.AIDescription != "" {
			fields = append(fields, output.KeyValue{Key: "AI Description", Value: *resp.AIDescription})
		}

		fmt.Print(f.FormatSingle(fields))
		fileHint(resp.ID, resp.CanRetry, resp.Notice)
		return nil
	},
}

var fileDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a file",
	Args:  exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		project, err := getProject()
		if err != nil {
			return err
		}

		confirm, _ := cmd.Flags().GetBool("confirm")
		if !confirm {
			return fmt.Errorf("must pass --confirm to delete file")
		}

		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid file ID: %s", args[0])
		}

		if err := apiClient.DeleteFile(project, id); err != nil {
			return err
		}

		if printJSON(map[string]any{"id": id, "status": "deleted"}) {
			return nil
		}
		fmt.Printf("%s File %d deleted\n", output.Success("✓"), id)
		return nil
	},
}

func init() {
	fileUploadCmd.Flags().String("label", "", "Label/description for the file")

	fileListCmd.Flags().String("search", "", "Search files by name")
	fileListCmd.Flags().Int("limit", 0, "Limit results")
	fileListCmd.Flags().Int("offset", 0, "Offset for pagination")

	fileDeleteCmd.Flags().Bool("confirm", false, "Confirm deletion (required)")

	fileCmd.AddCommand(fileUploadCmd, fileRetryCmd)
	fileCmd.AddCommand(fileListCmd)
	fileCmd.AddCommand(fileGetCmd)
	fileCmd.AddCommand(fileDeleteCmd)
	rootCmd.AddCommand(fileCmd)
}

func fileHint(id int, retry bool, notice string) {
	if notice != "" {
		fmt.Println(notice)
	}
	if retry {
		fmt.Printf("Try again with stompy file retry %d\n", id)
	}
}

func fileStatus(display, raw string) string {
	if display != "" {
		return display
	}
	return raw
}

var fileRetryCmd = &cobra.Command{
	Use: "retry <id>", Short: "Read a kept original again", Args: exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil || id <= 0 {
			return fmt.Errorf("invalid file ID: %s", args[0])
		}
		project, err := getProject()
		if err != nil {
			return err
		}
		receipt, err := apiClient.RetryFile(project, id)
		if err != nil {
			return err
		}
		if !printWire(receipt.WireJSON()) {
			fmt.Println(receipt.Message)
		}
		return nil
	},
}
