package api

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// FileResponse represents an uploaded file/document as returned by
// GET /projects/{name}/files (list items) and GET /projects/{name}/files/{id}.
// STOMPY-1967 item 7: the route answers `documents`/`title`/`size_bytes`, not
// the `files`/`filename`/`size` shape this used to decode.
type FileResponse struct {
	wireResponse
	ID               int       `json:"id"`
	Title            string    `json:"title"`
	FileType         string    `json:"file_type,omitempty"`
	MimeType         string    `json:"mime_type,omitempty"`
	S3URL            string    `json:"s3_url,omitempty"`
	SizeBytes        int       `json:"size_bytes"`
	ProgressDetail   string    `json:"progress_detail,omitempty"`
	DisplayStatus    string    `json:"display_status,omitempty"`
	Notice           string    `json:"notice,omitempty"`
	Reason           string    `json:"reason,omitempty"`
	CanRetry         bool      `json:"can_retry,omitempty"`
	ProcessingStatus string    `json:"processing_status,omitempty"`
	UploadedAt       time.Time `json:"uploaded_at,omitempty"`
	AIDescription    *string   `json:"ai_description,omitempty"`
}

// FileListResponse wraps a list of files (documents) for a project.
type FileListResponse struct {
	wireResponse
	Documents []FileResponse `json:"documents"`
	Total     int            `json:"total"`
	Limit     int            `json:"limit,omitempty"`
	Offset    int            `json:"offset,omitempty"`
}

// FileMetadata is the nested metadata object the upload endpoint returns —
// size and type live here, not at the top level, unlike the list/get shape.
type FileMetadata struct {
	FileType  string `json:"file_type,omitempty"`
	SizeBytes int    `json:"size_bytes"`
	Priority  string `json:"priority,omitempty"`
}

// FileUploadResponse decodes POST /projects/{name}/files. Distinct from
// FileResponse: size/type are nested in `metadata`, the timestamp key is
// `created_at` (not `uploaded_at`), and there's a `message` field.
type FileUploadResponse struct {
	wireResponse
	ID               int          `json:"id"`
	Title            string       `json:"title"`
	CreatedAt        time.Time    `json:"created_at"`
	Metadata         FileMetadata `json:"metadata"`
	S3URL            string       `json:"s3_url,omitempty"`
	DisplayStatus    string       `json:"display_status,omitempty"`
	Notice           string       `json:"notice,omitempty"`
	Reason           string       `json:"reason,omitempty"`
	CanRetry         bool         `json:"can_retry,omitempty"`
	ProcessingStatus string       `json:"processing_status,omitempty"`
	ContextID        *int         `json:"context_id,omitempty"`
	AIDescription    *string      `json:"ai_description,omitempty"`
	Message          string       `json:"message,omitempty"`
	IsDuplicate      bool         `json:"is_duplicate,omitempty"`     // same bytes already stored (STOMPY-3125)
	ReplacedFileID   *int         `json:"replaced_file_id,omitempty"` // the same-name file this replaces
}

// ListFiles fetches files for a project with optional search.
func (c *Client) ListFiles(project, search string, limit, offset int) (*FileListResponse, error) {
	params := url.Values{}
	if search != "" {
		params.Set("search", search)
	}
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	if offset > 0 {
		params.Set("offset", strconv.Itoa(offset))
	}

	var resp FileListResponse
	if err := c.Get(projectPath(project, "/files"), params, &resp); err != nil {
		return nil, fileError(err)
	}
	return &resp, nil
}

// GetFile fetches a single file by ID.
func (c *Client) GetFile(project string, id int) (*FileResponse, error) {
	var resp FileResponse
	if err := c.Get(projectPath(project, fmt.Sprintf("/files/%d", id)), nil, &resp); err != nil {
		return nil, fileError(err)
	}
	return &resp, nil
}

// UploadFile uploads a file with multipart form data.
func (c *Client) UploadFile(project, filePath, label string) (*FileUploadResponse, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("opening file: %w", err)
	}
	defer f.Close()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return nil, fmt.Errorf("creating form file: %w", err)
	}
	if _, err := io.Copy(part, f); err != nil {
		return nil, fmt.Errorf("copying file data: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("closing multipart writer: %w", err)
	}

	u := c.BaseURL + projectPath(project, "/files")
	if label != "" {
		// The route reads `label` as a query parameter, not a form field.
		sep := "?"
		if strings.Contains(u, "?") { // projectPath may already carry ?owner=
			sep = "&"
		}
		u += sep + url.Values{"label": {label}}.Encode()
	}

	if c.Verbose {
		fmt.Fprintf(os.Stderr, "[DEBUG] --> POST %s (multipart, file: %s)\n", u, filePath)
	}

	req, err := http.NewRequest(http.MethodPost, u, &body)
	if err != nil {
		return nil, fmt.Errorf("creating upload request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("User-Agent", c.UserAgent)
	if c.AuthToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.AuthToken)
	}

	start := time.Now()
	resp, err := c.send(req)
	elapsed := time.Since(start)
	if err != nil {
		return nil, fmt.Errorf("executing upload request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading upload response: %w", responseFailure(req.Method, err))
	}
	if c.Verbose {
		fmt.Fprintf(os.Stderr, "[DEBUG] <-- %d %s (%s, %d bytes)\n", resp.StatusCode, http.StatusText(resp.StatusCode), elapsed, len(respBody))
	}
	respBody = stripControls(respBody) // STOMPY-3502, after the wire byte count

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fileError(responseError(req.Method, resp.StatusCode, respBody))
	}

	printProjectNotice(respBody)
	var fileResp FileUploadResponse
	if err := decodeResponse(respBody, &fileResp); err != nil {
		return nil, fmt.Errorf("decoding upload response: %w", err)
	}
	return &fileResp, nil
}

// DeleteFile deletes a file by ID.
func (c *Client) DeleteFile(project string, id int) error {
	return fileError(c.Delete(projectPath(project, fmt.Sprintf("/files/%d", id)), nil))
}

// fileError renders the nested file refusal and preserves its wire receipt.
// Other routes have different detail objects, including ticket leases.
func fileError(err error) error {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return err
	}
	if code, message := nestedDetail(apiErr.payload); message != "" {
		apiErr.Message = message
		if apiErr.ErrorCode == "" {
			apiErr.ErrorCode = code
		}
	}
	return apiErr
}

func (c *Client) RetryFile(project string, id int) (*FileUploadResponse, error) {
	var receipt FileUploadResponse
	if err := c.Post(projectPath(project, fmt.Sprintf("/files/%d/retry", id)), nil, &receipt); err != nil {
		return nil, fileError(err)
	}
	return &receipt, nil
}
