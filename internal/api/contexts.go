package api

import (
	"fmt"
	"net/url"
	"strconv"
	"time"
)

type ContextCreateRequest struct {
	Topic      string `json:"topic"`
	Content    string `json:"content"`
	Priority   string `json:"priority,omitempty"`
	Tags       string `json:"tags,omitempty"`
	ForceStore bool   `json:"force_store,omitempty"`
	// STOMPY-4100: omitted, the server inherits the previous version's class.
	Volatility string `json:"volatility,omitempty"`
}

type ContextUpdateRequest struct {
	Content    string `json:"content,omitempty"`
	Priority   string `json:"priority,omitempty"`
	Tags       string `json:"tags,omitempty"`
	Volatility string `json:"volatility,omitempty"` // STOMPY-4100
}

type ContextResponse struct {
	wireResponse
	ID           int        `json:"id"`
	Topic        string     `json:"topic"`
	Version      string     `json:"version"`
	Priority     string     `json:"priority"`
	Tags         []string   `json:"tags"`
	Preview      *string    `json:"preview,omitempty"`
	KeyConcepts  []string   `json:"key_concepts,omitempty"`
	ContentHash  *string    `json:"content_hash,omitempty"`
	LockedAt     *time.Time `json:"locked_at,omitempty"`
	LastAccessed *time.Time `json:"last_accessed,omitempty"`
	AccessCount  int        `json:"access_count"`
}

type ContextDetailResponse struct {
	Contradiction string `json:"contradiction,omitempty"`
	ContextResponse
	Content  string           `json:"content"`
	Versions []VersionSummary `json:"versions,omitempty"`
	// STOMPY-4100: the declared D4/D7 class; empty when undeclared.
	Volatility string `json:"volatility,omitempty"`
}

type VersionSummary struct {
	Version   string     `json:"version"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
}

// ContextCreateResponse decodes POST /projects/{name}/contexts (context lock).
// STOMPY-1967 item 1: the live route has no "status" field — it returns
// id/topic/version plus a dashboard url — so -o json has an object worth
// printing.
type ContextCreateResponse struct {
	wireResponse
	ID      int    `json:"id"`
	Topic   string `json:"topic"`
	Version string `json:"version"`
	URL     string `json:"url,omitempty"`
}

// ContextDeleteResponse decodes DELETE /projects/{name}/contexts/{topic}
// (context unlock). STOMPY-1967 item 1: the live route answers
// deleted_count/versions_deleted, not "status", plus a dashboard url.
type ContextDeleteResponse struct {
	Topic           string   `json:"topic"`
	Archived        bool     `json:"archived"`
	DeletedCount    int      `json:"deleted_count,omitempty"`
	VersionsDeleted []string `json:"versions_deleted,omitempty"`
	URL             string   `json:"url,omitempty"`
}

type ContextMoveResponse struct {
	Status        string `json:"status"`
	Topic         string `json:"topic"`
	TargetProject string `json:"target_project"`
}

type ContextListResponse struct {
	wireResponse
	Contexts []ContextResponse `json:"contexts"`
	Total    int               `json:"total"`
}

func (c *Client) ListContexts(project string, priority, tags string, limit, offset int) (*ContextListResponse, error) {
	params := url.Values{}
	if priority != "" {
		params.Set("priority", priority)
	}
	if tags != "" {
		params.Set("tags", tags)
	}
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	if offset > 0 {
		params.Set("offset", strconv.Itoa(offset))
	}
	var resp ContextListResponse
	if err := c.Get(projectPath(project, "/contexts"), params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetContext(project, topic string, version string) (*ContextDetailResponse, error) {
	params := url.Values{}
	if version != "" {
		params.Set("version", version)
	}
	var resp ContextDetailResponse
	if err := c.Get(projectPath(project, fmt.Sprintf("/contexts/%s", url.PathEscape(topic))), params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) LockContext(project string, req ContextCreateRequest) (*ContextCreateResponse, error) {
	var resp ContextCreateResponse
	if err := c.Post(projectPath(project, "/contexts"), req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) UnlockContext(project, topic string, version string, force, noArchive bool) (*ContextDeleteResponse, error) {
	params := url.Values{}
	if version != "" {
		params.Set("version", version)
	}
	if force {
		params.Set("force", "true")
	}
	if noArchive {
		params.Set("archive", "false")
	}

	var resp ContextDeleteResponse
	if err := c.DeleteWithResult(projectPath(project, fmt.Sprintf("/contexts/%s", url.PathEscape(topic))), params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) UpdateContext(project, topic string, req ContextUpdateRequest) (*ContextResponse, error) {
	var resp ContextResponse
	// A lost response can hide a committed edit. Replaying it could undo a later version.
	if err := c.Put(projectPath(project, fmt.Sprintf("/contexts/%s", url.PathEscape(topic))), req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) MoveContext(project, topic, targetProject string) (*ContextMoveResponse, error) {
	body := map[string]string{"target_project": targetProject}
	var resp ContextMoveResponse
	if err := c.Post(projectPath(project, fmt.Sprintf("/contexts/%s/move", url.PathEscape(topic))), body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ContextLifecycleRequest is POST /projects/{name}/contexts/{topic}/lifecycle
// (STOMPY-2722). ReviewAfterDays is a pointer so an explicit 0 ("review now")
// is sent and an unset flag is not.
type ContextLifecycleRequest struct {
	State           string `json:"state"`
	ReviewAfterDays *int   `json:"review_after_days,omitempty"`
	Note            string `json:"note,omitempty"`
	RenewalKey      string `json:"renewal_key,omitempty"`
}

// ContextLifecycleResponse is the MCP set_lifecycle payload, field for field.
// An idempotent re-transition answers changed=false with a note and no
// previous/changelogged.
type ContextLifecycleResponse struct {
	Topic        string `json:"topic"`
	Lifecycle    string `json:"lifecycle"`
	Previous     string `json:"previous,omitempty"`
	Changed      bool   `json:"changed"`
	Changelogged string `json:"changelogged,omitempty"`
	ReviewAfter  string `json:"review_after,omitempty"`
	Note         string `json:"note,omitempty"`
	URL          string `json:"url,omitempty"`
}

func (c *Client) SetContextLifecycle(project, topic string, req ContextLifecycleRequest) (*ContextLifecycleResponse, error) {
	var resp ContextLifecycleResponse
	path := projectPath(project, fmt.Sprintf("/contexts/%s/lifecycle", url.PathEscape(topic)))
	if err := c.Post(path, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetContextLinks reads a context's typed links both ways
// (GET /projects/{p}/contexts/{topic}/edges, STOMPY-3125): "links" (outbound)
// and "cited_by" (inbound), each with topic, link_type, provenance and weight.
func (c *Client) GetContextLinks(project, topic string) (map[string]any, error) {
	var resp map[string]any
	if err := c.Get(projectPath(project, fmt.Sprintf("/contexts/%s/edges", url.PathEscape(topic))), nil, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}
