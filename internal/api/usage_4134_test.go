package api

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUsageWarningHalfUnits4134(t *testing.T) {
	var envelope usageWarningEnvelope
	if err := json.Unmarshal([]byte(`{"usage_warning":{"used":1000.5,"cap":1200,"pct":83,"resets_at":"2026-10-01T00:00:00Z","notice":"1,000.5 units. Each ticket costs 0.5."}}`), &envelope); err != nil {
		t.Fatal(err)
	}
	line := envelope.UsageWarning.Line()
	for _, part := range []string{"1,000.5", "ticket", "0.5"} {
		if !strings.Contains(strings.ToLower(line), part) {
			t.Errorf("missing %q in %q", part, line)
		}
	}
}
