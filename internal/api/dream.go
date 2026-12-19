package api

import (
	"encoding/json"
	"net/http"
)

// DispositionRequest mirrors the REST writer. Omitted days use server defaults.
type DispositionRequest struct {
	ProposalID       string  `json:"proposal_id"`
	Revision         int64   `json:"revision"`
	MaterialHash     string  `json:"material_hash"`
	CorpusGeneration string  `json:"corpus_generation"`
	TopicGeneration  int64   `json:"topic_generation"`
	Choice           string  `json:"choice"`
	OperationKey     string  `json:"operation_key"`
	Reason           *string `json:"reason,omitempty"`
	DeferDays        *int    `json:"defer_days,omitempty"`
	ApplyLifecycle   string  `json:"apply_lifecycle,omitempty"`
	ReviewAfterDays  *int    `json:"review_after_days,omitempty"`
}

// RecordDisposition sends one explicit decision. Retain the entire response,
// including unrecognized receipt fields and exact integer generations.
func (c *Client) RecordDisposition(project string, request DispositionRequest) (json.RawMessage, error) {
	body, _, err := c.Do(http.MethodPost, projectPath(project, "/dream/dispositions"), request, nil)
	if refusal, ok := err.(*APIError); ok {
		return refusal.payload, err
	}
	return body, err
}
