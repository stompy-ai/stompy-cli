package api

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

func (c *Client) DeleteTicket(project string, id int, confirm bool, expected *float64) (json.RawMessage, error) {
	q := url.Values{"confirm": {strconv.FormatBool(confirm)}}
	if expected != nil {
		q.Set("expected_updated_at", strconv.FormatFloat(*expected, 'f', -1, 64))
	}
	var result json.RawMessage
	err := c.DeleteWithResult(projectPath(project, fmt.Sprintf("/tickets/%d", id)), q, &result)
	return result, err
}

func (c *Client) TicketHistory(project string, id, limit, offset int) (json.RawMessage, error) {
	q := url.Values{"limit": {strconv.Itoa(limit)}, "offset": {strconv.Itoa(offset)}}
	var result json.RawMessage
	err := c.Get(projectPath(project, fmt.Sprintf("/tickets/%d/history", id)), q, &result)
	return result, err
}
