package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/output"
	"github.com/stompy-ai/stompy-cli/internal/update"
)

var updateBinary = update.SelfUpdate

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update stompy to the latest version",
	RunE: func(cmd *cobra.Command, args []string) error {
		if getOutputFormat() != "json" {
			fmt.Printf("Current version: %s\n", Version)
		}

		if err := updateBinary(Version); err != nil {
			return err
		}

		if printJSON(map[string]string{"previous_version": Version, "status": "updated"}) {
			return nil
		}
		fmt.Printf("%s stompy has been updated.\n", output.Success("✓"))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)
}
