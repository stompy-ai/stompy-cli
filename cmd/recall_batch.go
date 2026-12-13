package cmd

import (
	"encoding/json"
	"sort"
)

// RecallBatchItem is one topic's entry in a recall_batch result.
type RecallBatchItem struct {
	Topic   string `json:"topic"`
	Content string `json:"content,omitempty"`
	Preview string `json:"preview,omitempty"`
	Version string `json:"version,omitempty"`
	Found   bool   `json:"found"`
	Error   string `json:"error,omitempty"`
}

// RecallBatchResponse is the MCP recall_batch tool response. Since 6.6.x the
// server returns `results` as an OBJECT keyed by topic plus `found` /
// `not_found` lists (STOMPY-1921); older builds returned a list. Both parse.
type RecallBatchResponse struct {
	Results []RecallBatchItem
}

func (r *RecallBatchResponse) UnmarshalJSON(b []byte) error {
	var asList struct {
		Results []RecallBatchItem `json:"results"`
	}
	if err := json.Unmarshal(b, &asList); err == nil && asList.Results != nil {
		r.Results = asList.Results
		return nil
	}
	var asMap struct {
		Results  map[string]RecallBatchItem `json:"results"`
		Found    []string                   `json:"found"`
		NotFound []string                   `json:"not_found"`
	}
	if err := json.Unmarshal(b, &asMap); err != nil {
		return err
	}
	order := asMap.Found
	if len(order) == 0 {
		for k := range asMap.Results {
			order = append(order, k)
		}
		sort.Strings(order)
	}
	for _, topic := range order {
		item, ok := asMap.Results[topic]
		if !ok {
			continue
		}
		if item.Topic == "" {
			item.Topic = topic
		}
		item.Found = true
		r.Results = append(r.Results, item)
	}
	for _, topic := range asMap.NotFound {
		r.Results = append(r.Results, RecallBatchItem{Topic: topic, Found: false})
	}
	return nil
}
