package cmd

import (
	"fmt"

	"github.com/stompy-ai/stompy-cli/internal/api"
	"github.com/stompy-ai/stompy-cli/internal/output"
)

// Fetch only the authenticated caller's numeric identity for JSON. Old
// servers and expired credentials still get the local session summary.
func printWhoami(fields []output.KeyValue, token string) {
	if token != "" && getOutputFormat() == "json" {
		var me struct {
			InternalID int64 `json:"internal_id"`
		}
		client := api.NewClient(resolveAPIURL(), token, Version, flagVerbose)
		if err := client.Get("/auth/me", nil, &me); err == nil && me.InternalID > 0 {
			answer := map[string]any{"internal_id": me.InternalID}
			for _, field := range fields {
				answer[field.Key] = field.Value
			}
			printJSON(answer)
			return
		}
	}
	fmt.Print(getFormatter().FormatSingle(fields))
}
