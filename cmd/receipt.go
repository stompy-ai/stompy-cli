package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// Some mutations and ticket envelopes have a typed JSON contract. Preserve
// it while keeping private embedded fields away from the YAML encoder.
func printTypedReceipt(resp interface{ WireJSON() json.RawMessage }) bool {
	if getOutputFormat() == "yaml" {
		return printWire(resp.WireJSON())
	}
	return printJSON(resp)
}

func printWire(raw json.RawMessage) bool {
	if getOutputFormat() != "yaml" {
		return printJSON(raw)
	}
	// The API client already validated the JSON. Decode the full object so
	// omitted fields, nulls and server extensions survive the table projection.
	obj, err := responseObject(raw)
	if err != nil {
		fmt.Print(getFormatter().FormatRaw(map[string]string{"error": err.Error()}))
		return true
	}
	printReceiptObject(obj)
	return true
}

func printReceiptObject(obj map[string]any) {
	if !printJSON(obj) {
		fmt.Print(getFormatter().FormatRaw(yamlNumbers(obj)))
	}
}

// responseObject uses json.Number to avoid rounding large IDs. yaml.v3
// otherwise quotes these as strings. Give each numeric scalar its JSON type.
func yamlNumbers(value any) any {
	switch v := value.(type) {
	case map[string]any:
		for k, item := range v {
			v[k] = yamlNumbers(item)
		}
	case []any:
		for i, item := range v {
			v[i] = yamlNumbers(item)
		}
	case json.Number:
		tag := "!!int"
		if strings.ContainsAny(v.String(), ".Ee") {
			tag = "!!float"
		}
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: v.String()}
	}
	return value
}
