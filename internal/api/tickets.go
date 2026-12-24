package api

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

type TicketCreate struct {
	Title       string         `json:"title"`
	Description *string        `json:"description,omitempty"`
	Type        string         `json:"type"`
	Priority    string         `json:"priority"`
	Assignee    *string        `json:"assignee,omitempty"`
	Tags        []string       `json:"tags,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

type TicketUpdate struct {
	Title       *string  `json:"title,omitempty"`
	Description *string  `json:"description,omitempty"`
	Priority    *string  `json:"priority,omitempty"`
	Assignee    *string  `json:"assignee,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	// STOMPY-3247: opt in to REPLACE a non-empty description (STOMPY-2394).
	Confirm bool `json:"confirm,omitempty"`
}

type TicketResponse struct {
	wireResponse
	Unchanged    bool             `json:"unchanged,omitempty"`
	Message      string           `json:"message,omitempty"`
	ClaimedBy    *LeaseHolder     `json:"claimed_by,omitempty"`
	ClaimedAt    *float64         `json:"claimed_at,omitempty"`
	ClaimedUntil *float64         `json:"claimed_until,omitempty"`
	ID           int              `json:"id"`
	Title        string           `json:"title"`
	Description  *string          `json:"description,omitempty"`
	Type         string           `json:"type"`
	Status       string           `json:"status"`
	Priority     string           `json:"priority"`
	Assignee     *string          `json:"assignee,omitempty"`
	Tags         []string         `json:"tags,omitempty"`
	CreatedAt    *float64         `json:"created_at,omitempty"`
	UpdatedAt    *float64         `json:"updated_at,omitempty"`
	ClosedAt     *float64         `json:"closed_at,omitempty"`
	History      []TicketHistory  `json:"history,omitempty"`
	Links        []TicketLinkResp `json:"links,omitempty"`
	ContextLinks ContextLinkList  `json:"context_links,omitempty"` // STOMPY-3500
	URL          string           `json:"url,omitempty"`
	// STOMPY-4192: PREFIX-n as MCP shows it; the CLI checks a prefixed reference against it.
	DisplayID string `json:"display_id,omitempty"`
	// STOMPY-2455: create only. Advisory: the open tickets this one may repeat.
	PossibleDuplicates []DuplicateHint `json:"possible_duplicates,omitempty"`
	DuplicateGuidance  string          `json:"duplicate_guidance,omitempty"`
	DuplicateCheck     string          `json:"duplicate_check,omitempty"`
}

type DuplicateHint struct {
	ID         int     `json:"id"`
	DisplayID  string  `json:"display_id"`
	Title      string  `json:"title"`
	Status     string  `json:"status"`
	Similarity float64 `json:"similarity"`
}

type TicketHistory struct {
	Action    string  `json:"action"`
	Field     string  `json:"field,omitempty"`
	OldValue  *string `json:"old_value,omitempty"`
	NewValue  *string `json:"new_value,omitempty"`
	Timestamp float64 `json:"timestamp"`
}

// TicketListResponse decodes GET /projects/{name}/tickets. The route answers
// the kanban BOARD shape ({"columns":[{"status","count","tickets":[...]}],
// "total":N}) — STOMPY-1967 item 6. A flat {"tickets":[...],"total":N} shape
// (used by /tickets/search) is also accepted so this type stays reusable.
type TicketListResponse struct {
	wireResponse
	Tickets []TicketResponse
	Total   int
}

func (r *TicketListResponse) UnmarshalJSON(b []byte) error {
	var raw struct {
		Tickets []TicketResponse `json:"tickets"`
		Columns []BoardColumn    `json:"columns"`
		Total   int              `json:"total"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	r.Total = raw.Total
	if len(raw.Columns) > 0 {
		for _, col := range raw.Columns {
			r.Tickets = append(r.Tickets, col.Tickets...)
		}
		return nil
	}
	r.Tickets = raw.Tickets
	return nil
}

type TicketSearchResponse struct {
	wireResponse
	Results []TicketResponse `json:"tickets"`
	Total   int              `json:"total"`
	Query   string           `json:"query"`
}

type BoardColumn struct {
	Status  string           `json:"status"`
	Count   int              `json:"count"`
	Tickets []TicketResponse `json:"tickets"`
}

type BoardView struct {
	wireResponse
	Columns []BoardColumn `json:"columns"`
	Total   int           `json:"total"`
}

type LinkCreate struct {
	TargetID       int    `json:"target_id,omitempty"`
	ContextLabel   string `json:"context_label,omitempty"`
	ContextVersion string `json:"context_version,omitempty"`
	LinkType       string `json:"link_type"`
}

type TicketLinkResp struct {
	ID           int    `json:"id"`
	SourceID     int    `json:"source_id,omitempty"`
	TargetID     int    `json:"target_id,omitempty"`
	LinkType     string `json:"link_type"`
	TargetTitle  string `json:"target_title,omitempty"`
	TargetStatus string `json:"target_status,omitempty"`

	// stompy-ticketing 0.8.13 (STOMPY-2843/2847): viewer-relative fields.
	// PeerID == 0 means an older backend that did not send them.
	SourceTitle  string `json:"source_title,omitempty"`
	SourceStatus string `json:"source_status,omitempty"`
	PeerID       int    `json:"peer_id,omitempty"` // null (context rows) decodes to 0
	PeerTitle    string `json:"peer_title,omitempty"`
	PeerStatus   string `json:"peer_status,omitempty"`
	Direction    string `json:"direction,omitempty"`
	Relation     string `json:"relation,omitempty"`

	// stompy-ticketing 0.8.14 (STOMPY-2858): Kind is "ticket" or "context";
	// empty (older backend) means ticket. Context rows carry TicketID,
	// ContextLabel and ContextVersion instead of source/target/peer ids.
	Kind           string   `json:"kind,omitempty"`
	TicketID       int      `json:"ticket_id,omitempty"`
	ContextLabel   string   `json:"context_label,omitempty"`
	ContextVersion string   `json:"context_version,omitempty"` // "latest" or a version string
	CreatedAt      *float64 `json:"created_at,omitempty"`      // epoch seconds, as the server sends it

	// LegacyReversed marks an old-backend row whose ids ListLinks swapped;
	// its target_title/target_status then do not describe the counterpart.
	LegacyReversed bool `json:"-"`
}

type TransitionRequest struct {
	Reason    string `json:"reason,omitempty"`
	RevisitBy string `json:"revisit_by,omitempty"`
	Status    string `json:"status"`
}

func (c *Client) ListTickets(project string, status, ticketType, priority, assignee string, limit, offset int) (*TicketListResponse, error) {
	params := url.Values{}
	if assignee != "" {
		// STOMPY-3551: matched trimmed and case-insensitively by the server, as on MCP.
		params.Set("assignee", assignee)
	}
	if status != "" {
		// STOMPY-2526: list_project_tickets (src/api/routes/tickets.py) has no
		// status query param — it groups tickets into board columns and hides
		// terminal statuses unless include_terminal=true. Ask for everything
		// and narrow client-side below, or an explicit --status is silently
		// dropped by the server.
		params.Set("status", status)
		params.Set("include_terminal", "true")
	}
	if ticketType != "" {
		params.Set("type", ticketType)
	}
	if priority != "" {
		params.Set("priority", priority)
	}
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	if offset > 0 {
		params.Set("offset", strconv.Itoa(offset))
	}
	var resp TicketListResponse
	if err := c.Get(projectPath(project, "/tickets"), params, &resp); err != nil {
		return nil, err
	}
	if status != "" {
		filtered := resp.Tickets[:0]
		for _, t := range resp.Tickets {
			if t.Status == status {
				filtered = append(filtered, t)
			}
		}
		resp.Tickets = filtered
		resp.Total = len(filtered)
	}
	return &resp, nil
}

func (c *Client) GetTicket(project string, id int) (*TicketResponse, error) {
	return c.GetTicketByRef(project, strconv.Itoa(id))
}

// GetTicketByRef sends the reference as one segment to the configured API.
func (c *Client) GetTicketByRef(project, ref string) (*TicketResponse, error) {
	var resp TicketResponse
	if err := c.Get(projectPath(project, "/tickets/"+url.PathEscape(ref)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) CreateTicket(project string, req TicketCreate) (*TicketResponse, error) {
	var resp TicketResponse
	if err := c.Post(projectPath(project, "/tickets"), req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) UpdateTicket(project string, id int, req TicketUpdate) (*TicketResponse, error) {
	var resp TicketResponse
	if err := c.Put(projectPath(project, fmt.Sprintf("/tickets/%d", id)), req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) TransitionTicket(project string, id int, status string) (*TicketResponse, error) {
	return c.MoveTicket(project, id, TransitionRequest{Status: status})
}

func (c *Client) MoveTicket(project string, id int, body TransitionRequest) (*TicketResponse, error) {
	var resp TicketResponse
	if err := c.Post(projectPath(project, fmt.Sprintf("/tickets/%d/move", id)), body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CloseTicket delegates terminal status and transition ordering to the server.
func (c *Client) CloseTicket(project string, id int) (*TicketResponse, error) {
	var resp TicketResponse
	if err := c.Post(projectPath(project, fmt.Sprintf("/tickets/%d/close", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) SearchTickets(project, query string, ticketType, status string, limit int) (*TicketSearchResponse, error) {
	params := url.Values{}
	params.Set("query", query)
	if ticketType != "" {
		params.Set("type", ticketType)
	}
	if status != "" {
		params.Set("status", status)
	}
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	var resp TicketSearchResponse
	if err := c.Get(projectPath(project, "/tickets/search"), params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetBoard(project string, view, ticketType, status string) (*BoardView, error) {
	params := url.Values{}
	if view != "" {
		params.Set("view", view)
	}
	if ticketType != "" {
		params.Set("type", ticketType)
	}
	if status != "" {
		params.Set("status", status)
	}
	var resp BoardView
	if err := c.Get(projectPath(project, "/tickets/board"), params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) AddLink(project string, ticketID int, req LinkCreate) (*TicketLinkResp, error) {
	var resp TicketLinkResp
	if err := c.Post(projectPath(project, fmt.Sprintf("/tickets/%d/links", ticketID)), req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) ListLinks(project string, ticketID int) ([]TicketLinkResp, error) {
	var resp []TicketLinkResp
	if err := c.Get(projectPath(project, fmt.Sprintf("/tickets/%d/links", ticketID)), nil, &resp); err != nil {
		return nil, err
	}
	// STOMPY-2527: the server's link row is fetched with a UNION of two
	// directions (stompy-ticketing's _get_links_for_ticket); when this
	// ticket is the LINK'S target, target_title/target_status already
	// resolve to the other ticket, but the row's own target_id column is
	// still ticketID itself. Normalize so target_id always names the OTHER
	// ticket, regardless of which side of the link we queried from.
	for i := range resp {
		// STOMPY-2847: rows with peer_* are already viewer-relative.
		if resp[i].Kind != "context" && resp[i].PeerID == 0 && resp[i].TargetID == ticketID {
			resp[i].LegacyReversed = true
			resp[i].SourceID, resp[i].TargetID = resp[i].TargetID, resp[i].SourceID
		}
	}
	return resp, nil
}

func (c *Client) RemoveLink(project string, ticketID, linkID int) error {
	return c.RemoveLinkByKind(project, ticketID, linkID, "")
}

// RemoveLinkByKind puts the kind in the path. Older servers reject that
// path instead of ignoring a query parameter and deleting the wrong row.
func (c *Client) RemoveLinkByKind(project string, ticketID, linkID int, kind string) error {
	ref := strconv.Itoa(linkID)
	if kind != "" {
		if kind != "ticket" && kind != "context" {
			return fmt.Errorf("invalid link kind: %s", kind)
		}
		ref = kind + ":" + ref
	}
	return c.Delete(projectPath(project, fmt.Sprintf("/tickets/%d/links/%s", ticketID, ref)), nil)
}

// ContextLinkResp is one ticket->context link (stompy-ticketing ContextLinkResponse).
type ContextLinkResp struct {
	ID             int    `json:"id"`
	TicketID       int    `json:"ticket_id"`
	ContextLabel   string `json:"context_label"`
	ContextVersion string `json:"context_version"`
	LinkType       string `json:"link_type"`
}

// ContextLinkList decodes context_links, whose items the server types as
// ContextLinkResponse | str; string items carry nothing to show and are skipped.
type ContextLinkList []ContextLinkResp

func (l *ContextLinkList) UnmarshalJSON(b []byte) error {
	var raw []json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	out := ContextLinkList{}
	for _, item := range raw {
		var c ContextLinkResp
		if json.Unmarshal(item, &c) == nil && c.ContextLabel != "" {
			out = append(out, c)
		}
	}
	*l = out
	return nil
}
