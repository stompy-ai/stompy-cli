package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/stompy-ai/stompy-cli/internal/output"
)

func printContextWrite(action, topic, version, url string, receipt json.RawMessage) {
	fmt.Printf("%s Context %s: %s (version %s)\n", output.Success("✓"), action, output.Teal(topic), version)
	if url != "" {
		fmt.Println(url)
	}

	// Read optional advisories only for human output. An unexpected notes
	// shape must never turn a successful write into a command failure.
	if !isTableOutput() {
		return
	}
	var advice struct {
		Notes []string `json:"notes"`
	}
	if json.Unmarshal(receipt, &advice) != nil {
		return
	}
	for _, note := range advice.Notes {
		fmt.Fprintln(os.Stderr, "note:", note)
	}
}
