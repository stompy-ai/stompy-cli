package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	maxRetries     = 2
	retryBaseDelay = 1 * time.Second
)

type Client struct {
	BaseURL    string
	AuthToken  string
	UserAgent  string
	Version    string // CLI version (e.g., "0.2.0" or "dev")
	HTTPClient *http.Client
	Verbose    bool
	NoCache    bool // When true, sends Cache-Control: no-cache (consumed after each Do call)

	// Server version info (populated from response headers)
	APIVersion   string // X-Stompy-API-Version
	compatWarned bool   // only warn once per invocation
}

func NewClient(baseURL, authToken, version string, verbose bool) *Client {
	ua := "stompy-cli/dev"
	if version != "" && version != "dev" {
		ua = "stompy-cli/" + version
	}
	return &Client{
		BaseURL:   strings.TrimRight(baseURL, "/"),
		AuthToken: authToken,
		UserAgent: ua,
		Version:   version,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		Verbose: verbose,
	}
}

func (c *Client) Do(method, path string, body any, params url.Values) ([]byte, int, error) {
	if emptyProjectSegment(path) {
		return nil, 0, errEmptyProject
	}
	accountKeys := path == "/account-keys" || strings.HasPrefix(path, "/account-keys/")
	accountMint := method == http.MethodPost && path == "/account-keys"
	verbose := c.Verbose && !accountMint
	u := c.BaseURL + path
	if len(params) > 0 {
		sep := "?"
		if strings.Contains(u, "?") { // projectPath may already carry ?owner=
			sep = "&"
		}
		u += sep + params.Encode()
	}

	var reqBytes []byte
	if body != nil {
		var err error
		reqBytes, err = json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("marshaling request body: %w", err)
		}
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "[DEBUG] --> %s %s\n", method, u)
		if len(reqBytes) > 0 {
			preview := string(reqBytes)
			if len(preview) > 200 {
				preview = preview[:200] + "..."
			}
			fmt.Fprintf(os.Stderr, "[DEBUG]     Body: %s\n", preview)
		}
	}

	retries := 0
	if isRead(method) {
		retries = maxRetries
	}

	var lastErr error
	var retryAfter time.Duration // set from a 503's Retry-After header (STOMPY-2504); 0 means use the default backoff
	for attempt := 0; attempt <= retries; attempt++ {
		if attempt > 0 {
			delay := retryBaseDelay * time.Duration(1<<(attempt-1))
			if retryAfter > 0 {
				delay = retryAfter
			}
			if verbose {
				fmt.Fprintf(os.Stderr, "[DEBUG]     Retry %d/%d after %s\n", attempt, retries, delay)
			}
			time.Sleep(delay)
		}

		var reqBody io.Reader
		if len(reqBytes) > 0 {
			reqBody = bytes.NewReader(reqBytes)
		}

		req, err := http.NewRequest(method, u, reqBody)
		if err != nil {
			return nil, 0, fmt.Errorf("creating request: %w", err)
		}

		if c.AuthToken != "" {
			req.Header.Set("Authorization", "Bearer "+c.AuthToken)
		}
		req.Header.Set("User-Agent", c.UserAgent)

		if c.NoCache {
			req.Header.Set("Cache-Control", "no-cache")
		}

		if body != nil && (method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch) {
			req.Header.Set("Content-Type", "application/json")
		}

		start := time.Now()
		resp, err := c.send(req)
		elapsed := time.Since(start)

		if err != nil {
			if accountMint {
				return nil, 0, fmt.Errorf("account key request failed. %s", uncertainWrite)
			}
			if verbose {
				fmt.Fprintf(os.Stderr, "[DEBUG] <-- ERROR after %s: %v\n", elapsed, err)
			}
			lastErr = fmt.Errorf("executing request: %w", err)
			continue
		}

		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			if accountMint {
				return nil, resp.StatusCode, fmt.Errorf("incomplete account key receipt. %s", uncertainWrite)
			}
			return nil, resp.StatusCode, fmt.Errorf("reading response body: %w", responseFailure(method, err))
		}
		// A typed refusal also ends a read on 503. Never hand a mint body
		// to the generic error decoder, which can retain and print raw JSON.
		if accountKeys && resp.StatusCode >= 400 {
			if refusal := accountKeyRefusal(resp.StatusCode, stripControls(respBody)); refusal != nil {
				return nil, resp.StatusCode, refusal
			}
		}
		// A mint receipt can contain a bearer secret. Never pass it through
		// debug previews, notices, generic error payloads or response headers.
		if accountMint {
			if resp.StatusCode != http.StatusCreated {
				return nil, resp.StatusCode, accountMintError(resp.StatusCode)
			}
			c.NoCache = false
			return stripControls(respBody), resp.StatusCode, nil
		}
		wireBytes := len(respBody)
		respBody = stripControls(respBody) // STOMPY-3502; the debug preview below prints it

		// Reset NoCache after each successful response
		c.NoCache = false

		if verbose {
			fmt.Fprintf(os.Stderr, "[DEBUG] <-- %d %s (%s, %d bytes)\n", resp.StatusCode, http.StatusText(resp.StatusCode), elapsed, wireBytes)
			if xCache := resp.Header.Get("X-Cache"); xCache != "" {
				fmt.Fprintf(os.Stderr, "[DEBUG]     X-Cache: %s\n", xCache)
			}
			if len(respBody) > 0 && !isKeyMint(method, path) {
				preview := string(respBody)
				if len(preview) > 300 {
					preview = preview[:300] + "..."
				}
				fmt.Fprintf(os.Stderr, "[DEBUG]     Body: %s\n", preview)
			}
		}

		// Check server compatibility headers (once per invocation)
		if !c.compatWarned {
			if apiVer := resp.Header.Get("X-Stompy-API-Version"); apiVer != "" {
				c.APIVersion = apiVer
			}
			if minCLI := resp.Header.Get("X-Stompy-Min-CLI-Version"); minCLI != "" {
				if warn := CheckCompat(c.Version, minCLI); warn != "" {
					fmt.Fprintln(os.Stderr, warn)
					c.compatWarned = true
				}
			}
		}

		if isRetryableStatus(resp.StatusCode) {
			// Preserve a deliberate refusal (STOMPY-2504). Only a read
			// with an unstructured gateway response gets another attempt.
			apiErr := responseError(method, resp.StatusCode, respBody)
			if !isRead(method) || apiErr.Detail != "" {
				if apiErr.Message == "" {
					apiErr.Message = http.StatusText(resp.StatusCode)
				}
				return nil, resp.StatusCode, apiErr
			}
			apiErr.Message = http.StatusText(resp.StatusCode)
			lastErr = apiErr
			retryAfter = parseRetryAfterHeader(resp.Header.Get("Retry-After"))
			continue
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			apiErr := responseError(method, resp.StatusCode, respBody)
			if apiErr.Message == "" {
				apiErr.Message = http.StatusText(resp.StatusCode)
			}
			return nil, resp.StatusCode, apiErr
		}

		printUsageWarning(respBody)
		printProjectNotice(respBody)
		return respBody, resp.StatusCode, nil
	}

	return nil, 0, lastErr
}

// parseRetryAfterHeader reads a Retry-After header as whole seconds
// (STOMPY-2504); the HTTP-date form and anything else unparseable yield 0,
// which leaves the default exponential backoff in place.
func parseRetryAfterHeader(v string) time.Duration {
	secs, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || secs < 0 {
		return 0
	}
	return time.Duration(secs) * time.Second
}

// A retry can overwrite a later edit or delete a recreated resource.
// Keep new methods single-attempt unless explicitly known to be reads.
func isRead(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	return false
}

func isRetryableStatus(code int) bool {
	switch code {
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

func (c *Client) Get(path string, params url.Values, result any) error {
	data, _, err := c.Do(http.MethodGet, path, nil, params)
	if err != nil {
		return err
	}
	if result != nil {
		if err := decodeResponse(data, result); err != nil {
			return fmt.Errorf("decoding response: %w", err)
		}
	}
	return nil
}

func (c *Client) Post(path string, body any, result any) error {
	data, _, err := c.Do(http.MethodPost, path, body, nil)
	if err != nil {
		return err
	}
	if result != nil {
		if err := decodeResponse(data, result); err != nil {
			return fmt.Errorf("decoding response: %w", err)
		}
	}
	return nil
}

func (c *Client) Put(path string, body any, result any) error {
	data, _, err := c.Do(http.MethodPut, path, body, nil)
	if err != nil {
		return err
	}
	if result != nil {
		if err := decodeResponse(data, result); err != nil {
			return fmt.Errorf("decoding response: %w", err)
		}
	}
	return nil
}

func (c *Client) Patch(path string, body any, result any) error {
	data, _, err := c.Do(http.MethodPatch, path, body, nil)
	if err != nil {
		return err
	}
	if result != nil {
		if err := json.Unmarshal(data, result); err != nil {
			return fmt.Errorf("decoding response: %w", err)
		}
	}
	return nil
}

func (c *Client) Delete(path string, params url.Values) error {
	_, _, err := c.Do(http.MethodDelete, path, nil, params)
	return err
}

// DeleteWithResult performs a DELETE and decodes the JSON response body.
// Use for endpoints that return data (e.g. context unlock returns ContextDeleteResponse).
func (c *Client) DeleteWithResult(path string, params url.Values, result any) error {
	data, statusCode, err := c.Do(http.MethodDelete, path, nil, params)
	if err != nil {
		return err
	}
	if result != nil && statusCode != http.StatusNoContent && len(data) > 0 {
		if err := json.Unmarshal(data, result); err != nil {
			return fmt.Errorf("decoding response: %w", err)
		}
	}
	return nil
}

// Mint responses are show-once credentials. Never include a verbose preview.
func isKeyMint(method, path string) bool {
	path, _, _ = strings.Cut(path, "?")
	return method == http.MethodPost && (strings.HasSuffix(path, "/api-key") || path == "/account-keys")
}

// errEmptyProject refuses a project route built from an empty name (STOMPY-3482):
// "/projects/" is the LIST route, and its body decoded as one zero-valued project,
// so `project info ""` printed a blank record and exited 0.
var errEmptyProject = errors.New("project name is empty: pass the project to act on")

// emptyProjectSegment reports a "/projects/<name>..." path whose <name> is empty,
// as projectPath builds it from "" or "owner/". "/projects" itself is the list.
func emptyProjectSegment(path string) bool {
	rest, ok := strings.CutPrefix(path, "/projects/")
	return ok && (rest == "" || rest[0] == '/' || rest[0] == '?')
}
