package cmd

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/toon-format/toon-go"
)

// printJSON lets a command with a human summary return its underlying
// object instead. Keep table and YAML behaviour independent of this flag.
func printJSON(value any) bool {
	if getOutputFormat() != "json" {
		return false
	}
	fmt.Print(getFormatter().FormatRaw(value))
	return true
}

// The server's Python TOON encoder spells the default comma delimiter
// explicitly in tabular headers. The Go decoder expects it omitted.
// Anchor to whole header lines so quoted content stays byte-for-byte intact.
var tabularHeader = regexp.MustCompile(`(?m)^([ ]*(?:- )?(?:[a-zA-Z_][a-zA-Z0-9_.-]*|"[^"]*")?\[[0-9]+),\](\{[^\n]*\}:)$`)

// Read the complete tool payload before the table-specific projections drop
// unknown fields or turn a batch into a succession of individual summaries.
func printToolJSON(tool string, args map[string]any) error {
	text, err := mcpClient.CallTool(tool, args)
	if err != nil {
		return err
	}
	var value any
	if json.Valid([]byte(text)) {
		value = json.RawMessage(text)
		var refusal struct {
			Error   string
			Message string
		}
		if json.Unmarshal([]byte(text), &refusal) == nil && refusal.Error != "" {
			return fmt.Errorf("%s: %s", refusal.Error, refusal.Message)
		}
	} else {
		if code, message, ok := toolTextRefusal(text); ok {
			return fmt.Errorf("%s: %s", code, message)
		}
		value, err = toon.DecodeString(tabularHeader.ReplaceAllString(text, "$1]$2"))
		if err != nil {
			return fmt.Errorf("decoding %s result: %w", tool, err)
		}
	}
	printJSON(value)
	return nil
}
