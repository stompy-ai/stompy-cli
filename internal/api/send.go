package api

import (
	"fmt"
	"net/http"
)

const uncertainWrite = "The change may have been saved. Check the current state before retrying."

// Do not let net/http replay a write on 307/308 or turn it into a successful
// GET on 301/302/303. Keep the shared client's redirect policy for reads.
func (c *Client) send(req *http.Request) (*http.Response, error) {
	if isRead(req.Method) {
		return c.HTTPClient.Do(req)
	}
	client := *c.HTTPClient
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return nil, responseFailure(req.Method, err)
	}
	return resp, nil
}

func responseFailure(method string, err error) error {
	if isRead(method) {
		return err
	}
	return fmt.Errorf("%w. %s", err, uncertainWrite)
}
