package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// resolveContent reads content from --content flag, @file reference, or stdin.
func resolveContent(cmd *cobra.Command) (string, error) {
	contentFlag, _ := cmd.Flags().GetString("content")

	// Lock accepts an implicit pipe. Updates replace content, so only read
	// stdin when explicitly requested, even if a harness leaves a pipe open.
	update := cmd.Name() == "update"
	if update && contentFlag == "" {
		return "", fmt.Errorf("--content is required for update (use --content - for piped stdin)")
	}
	if contentFlag == "" || (update && contentFlag == "-") {
		stat, err := os.Stdin.Stat()
		if err != nil || stat.Mode()&os.ModeCharDevice != 0 || (update && stat.Mode()&os.ModeNamedPipe == 0) {
			return "", fmt.Errorf("--content requires text, @file or piped stdin")
		}
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("reading stdin: %w", err)
		}
		if update && len(data) == 0 {
			return "", fmt.Errorf("--content requires nonempty stdin")
		}
		return string(data), nil
	}

	// @file reference
	if strings.HasPrefix(contentFlag, "@") {
		filePath := strings.TrimPrefix(contentFlag, "@")
		data, err := os.ReadFile(filePath)
		if err != nil {
			return "", fmt.Errorf("reading file %q: %w", filePath, err)
		}
		return string(data), nil
	}

	return contentFlag, nil
}
