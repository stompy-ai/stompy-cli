package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// ConflictItem is one side of a conflict (STOMPY-1462: matches the backend's
// nested item_a/item_b shape, not a flat "topic" pair).
type ConflictItem struct {
	Topic       string   `json:"topic,omitempty"`
	Answer      string   `json:"answer,omitempty"`
	SavedAt     *float64 `json:"saved_at,omitempty"`
	Newer       bool     `json:"newer,omitempty"`
	Archived    bool     `json:"archived,omitempty"`
	Stale       bool     `json:"stale,omitempty"`
	Changed     bool     `json:"changed,omitempty"`
	ItemType    string   `json:"item_type"`
	ItemID      int      `json:"item_id"`
	Excerpt     string   `json:"excerpt,omitempty"`
	FullContent string   `json:"full_content,omitempty"`
	CreatedAt   *float64 `json:"created_at,omitempty"`
}

// ConflictResponse represents a detected conflict between contexts.
// Field shape and types (id is a string UUID; timestamps are epoch floats)
// mirror src/api/routes/conflicts.py::ConflictResponse exactly — the CLI's
// previous flat ContextATopic/ContextBTopic shape never matched what the
// server returns (STOMPY-1462).
type ConflictResponse struct {
	Prompt   string `json:"prompt,omitempty"`
	Question string `json:"question,omitempty"`
	Choices  []struct {
		Label      string `json:"label"`
		Resolution string `json:"resolution"`
		Archives   string `json:"archives"`
	} `json:"choices,omitempty"`
	wireResponse
	ID                string       `json:"id"`
	ProjectID         string       `json:"project_id"`
	ItemA             ConflictItem `json:"item_a"`
	ItemB             ConflictItem `json:"item_b"`
	DetectionMethod   string       `json:"detection_method"`
	Confidence        float64      `json:"confidence"`
	ContradictionType string       `json:"contradiction_type"`
	Status            string       `json:"status"`
	Resolution        *string      `json:"resolution,omitempty"`
	ResolvedBy        *string      `json:"resolved_by,omitempty"`
	ResolvedAt        *float64     `json:"resolved_at,omitempty"`
	ResolutionNotes   *string      `json:"resolution_notes,omitempty"`
	CreatedAt         *float64     `json:"created_at,omitempty"`
	// ArchivedContext is present on a keep_a/keep_b resolve response
	// (STOMPY-2663): which topic the resolution archived, or why nothing was.
	ArchivedContext *ArchivedContext `json:"archived_context,omitempty"`
}

// ArchivedContext mirrors src/api/routes/conflicts_models.py's
// ConflictResponse.archived_context. Archived=false carries a Reason
// (same_topic, already_archived, loser_gone, winner_gone, not_a_context).
type ArchivedContext struct {
	Archived          bool   `json:"archived"`
	Topic             string `json:"topic,omitempty"`
	Version           string `json:"version,omitempty"`
	KeptTopic         string `json:"kept_topic,omitempty"`
	PreviousLifecycle string `json:"previous_lifecycle,omitempty"`
	Reason            string `json:"reason,omitempty"`
	Undo              string `json:"undo,omitempty"`
}

// FullScan describes the project-wide scan separately from stored rows.
type FullScan struct {
	Status       string `json:"status"`
	QueuedAt     string `json:"queued_at"`
	FinishedAt   string `json:"finished_at"`
	NotesChecked *int   `json:"notes_checked"`
	NotesTotal   *int   `json:"notes_total"`
	Reason       string `json:"reason"`
	NotesScanned *int   `json:"notes_scanned"`
}

// ConflictListResponse wraps a list of conflicts.
type ConflictListResponse struct {
	Scan *FullScan `json:"scan"`
	wireResponse
	Conflicts     []ConflictResponse `json:"conflicts"`
	Total         int                `json:"total"`
	PendingCount  int                `json:"pending_count"`
	ResolvedCount int                `json:"resolved_count"`
}

// ConflictDetectRequest triggers conflict detection.
type ConflictDetectRequest struct {
	Scope string `json:"scope,omitempty"` // "all", "recent", or "specific_ids"
}

// ConflictDetectResponse is the result of a synchronous (scope != "all")
// detection run.
type ConflictDetectResponse struct {
	ConflictsFound         int     `json:"conflicts_found"`
	AutoResolved           int     `json:"auto_resolved"`
	Pending                int     `json:"pending"`
	ProcessingTimeMs       float64 `json:"processing_time_ms"`
	Status                 string  `json:"status"`
	Reason                 string  `json:"reason"`
	Hint                   string  `json:"hint"`
	PairsExamined          *int    `json:"pairs_examined"`
	PairsTotal             *int    `json:"pairs_total"`
	UnjudgedPairs          int     `json:"unjudged_pairs"`
	UnjudgedIDs            [][]int `json:"unjudged_ids"`
	LikelyUnconfirmedPairs int     `json:"likely_unconfirmed_pairs"`
	LikelyUnconfirmedIDs   [][]int `json:"likely_unconfirmed_ids"`
	// Raw retains fields the table does not model, including future metadata.
	Raw json.RawMessage `json:"-"`
}

// ConflictDetectQueuedResponse is returned (HTTP 202) for scope="all", which
// the server queues as a background job instead of blocking the request
// (STOMPY-1389 — a full scan can run minutes). ConflictsFound is not known
// yet; poll `conflict list` for results.
type ConflictDetectQueuedResponse struct {
	Status  string          `json:"status"`
	JobID   string          `json:"job_id"`
	Scope   string          `json:"scope"`
	Message string          `json:"message"`
	Raw     json.RawMessage `json:"-"`
}

// ConflictResolveRequest resolves a conflict.
type ConflictResolveRequest struct {
	Resolution string `json:"resolution"` // "dismiss", "keep_a", "keep_b", "merge"
}

// ListConflicts fetches conflicts with optional status filter.
// project_id is a QUERY PARAM on the server (GET /conflicts?project_id=...),
// not a path segment — /projects/{project}/conflicts has never existed
// (STOMPY-1462).
func (c *Client) ListConflicts(project, status string, limit, offset int) (*ConflictListResponse, error) {
	params := url.Values{}
	params.Set("project_id", project)
	if status != "" {
		params.Set("status", status)
	}
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	if offset > 0 {
		params.Set("offset", strconv.Itoa(offset))
	}

	var resp ConflictListResponse
	if err := c.Get("/conflicts", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetConflict fetches a single conflict by ID (a string UUID, not an int).
func (c *Client) GetConflict(project string, id string) (*ConflictResponse, error) {
	params := url.Values{"project_id": {project}}
	var resp ConflictResponse
	if err := c.Get(fmt.Sprintf("/conflicts/%s", id), params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DetectConflicts triggers conflict detection. For scope="all" the server
// queues the scan and returns HTTP 202 with a job handle instead of the
// completed-scan summary (STOMPY-1389); queued is non-nil in that case.
func (c *Client) DetectConflicts(project string, req ConflictDetectRequest) (resp *ConflictDetectResponse, queued *ConflictDetectQueuedResponse, err error) {
	params := url.Values{"project_id": {project}}
	data, statusCode, err := c.Do(http.MethodPost, "/conflicts/detect", req, params)
	if err != nil {
		return nil, nil, err
	}

	if statusCode == http.StatusAccepted {
		queued = &ConflictDetectQueuedResponse{}
		if err := json.Unmarshal(data, queued); err != nil {
			return nil, nil, fmt.Errorf("decoding queued response: %w", err)
		}
		queued.Raw = data
		return nil, queued, nil
	}

	resp = &ConflictDetectResponse{}
	if err := json.Unmarshal(data, resp); err != nil {
		return nil, nil, fmt.Errorf("decoding response: %w", err)
	}
	resp.Raw = data
	return resp, nil, nil
}

// ResolveConflict resolves a conflict by ID (a string UUID, not an int).
func (c *Client) ResolveConflict(project string, id string, req ConflictResolveRequest) (*ConflictResponse, error) {
	params := url.Values{"project_id": {project}}
	var resp ConflictResponse
	path := fmt.Sprintf("/conflicts/%s/resolve?%s", id, params.Encode())
	if err := c.Post(path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
