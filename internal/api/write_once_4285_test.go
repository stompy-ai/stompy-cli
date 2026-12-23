package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// A lost reply can follow a commit. A second send would silently replace
// the next writer's ticket priority or delete a newly recreated resource.
func TestWriteOnce4285(t *testing.T) {
	high := "high"
	file := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(file, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, method string
		status       int
		send         func(*Client) error
	}{
		{"ticket-update", "PUT", 504, func(c *Client) error { _, err := c.UpdateTicket("proj", 7, TicketUpdate{Priority: &high}); return err }},
		{"project-metadata", "PATCH", 502, func(c *Client) error {
			_, err := c.SetProjectMetadata("proj", ProjectMetadataUpdate{Purpose: &high})
			return err
		}},
		{"project-delete", "DELETE", 503, func(c *Client) error { return c.DeleteProject("proj") }},
		{"unlink", "DELETE", 504, func(c *Client) error { _, err := c.UnlinkProject("proj", "other", ""); return err }},
		{"revoke-key", "DELETE", 502, func(c *Client) error { return c.RevokeProjectKey("proj") }},
		{"delete-ticket", "DELETE", 503, func(c *Client) error { _, err := c.DeleteTicket("proj", 7, true, nil); return err }},
		{"remove-link", "DELETE", 504, func(c *Client) error { return c.RemoveLink("proj", 7, 3) }},
		{"delete-file", "DELETE", 502, func(c *Client) error { return c.DeleteFile("proj", 7) }},
		{"unlock", "DELETE", 503, func(c *Client) error { _, err := c.UnlockContext("proj", "note", "", false, false); return err }},
		{"release-name", "DELETE", 504, func(c *Client) error { _, err := c.ReleaseProjectName("proj", "alias"); return err }},
		{"context-update", "PUT", 504, func(c *Client) error {
			_, err := c.UpdateContext("proj", "note", ContextUpdateRequest{Content: "A"})
			return err
		}},
		{"upload", "POST", 502, func(c *Client) error { _, err := c.UploadFile("proj", file, "file"); return err }},
		{"create", "POST", 503, func(c *Client) error { return c.Post("/projects", map[string]string{"name": "p"}, nil) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tc.method {
					t.Errorf("method = %s", r.Method)
				}
				if calls.Add(1) == 1 {
					http.Error(w, "gateway", tc.status)
					return
				}
				w.Write([]byte("{}"))
			}))
			defer srv.Close()
			err := tc.send(NewClient(srv.URL, "tok", "dev", false))
			var apiErr *APIError
			if calls.Load() != 1 || !errors.As(err, &apiErr) || apiErr.StatusCode != tc.status || !strings.Contains(err.Error(), "may have been saved") {
				t.Fatalf("calls=%d err=%v, want one attempt and an uncertain outcome with HTTP %d", calls.Load(), err, tc.status)
			}
		})
	}
}

func TestWriteRedirect4285(t *testing.T) {
	for _, method := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		t.Run(method, func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if calls.Add(1) == 1 {
					http.Redirect(w, r, "/other", 307)
				}
			}))
			defer srv.Close()
			_, _, err := NewClient(srv.URL, "tok", "dev", false).Do(method, "/original", map[string]string{"value": "A"}, nil)
			if calls.Load() != 1 || err == nil {
				t.Fatalf("calls=%d err=%v", calls.Load(), err)
			}
		})
	}
}

func TestLostWriteResponse4285(t *testing.T) {
	for _, stage := range []string{"before-headers", "during-body"} {
		t.Run(stage, func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if stage == "before-headers" {
					panic(http.ErrAbortHandler)
				}
				w.Header().Set("Content-Length", "100")
				w.WriteHeader(http.StatusGatewayTimeout)
				_, _ = w.Write([]byte("truncated"))
			}))
			defer srv.Close()
			err := NewClient(srv.URL, "tok", "dev", false).Put("/projects/proj/tickets/7", map[string]string{"priority": "high"}, nil)
			if calls.Load() != 1 || err == nil || !strings.Contains(err.Error(), "may have been saved") {
				t.Fatalf("calls=%d err=%v", calls.Load(), err)
			}
		})
	}
}
