package cmd

// The D4/D7 volatility class on context lock/update/recall (STOMPY-4100).

import (
	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/output"
)

const volatilityHelp = "How long it stays true: permanent, durable, standard, volatile, " +
	"event_conditional (omitted: inherits)"

func volatilityFlag(cmd *cobra.Command) string {
	v, _ := cmd.Flags().GetString("volatility")
	return v
}

// volatilityFields is the recall line, present only when a class is declared.
func volatilityFields(v string) []output.KeyValue {
	if v == "" {
		return nil
	}
	return []output.KeyValue{{Key: "Volatility", Value: v}}
}

func init() {
	contextLockCmd.Flags().String("volatility", "", volatilityHelp)
	contextUpdateCmd.Flags().String("volatility", "", volatilityHelp)
}
