package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDispositionUnavailableCodeAlias(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(503)
		fmt.Fprint(w, `{"code":"DISPOSITION_UNAVAILABLE","detail":"Retry with the same operation_key"}`)
	}))
	defer srv.Close()
	_, _, err := NewClient(srv.URL, "tok", "dev", false).Do("POST", "/test", nil, nil)
	if e, ok := err.(*APIError); !ok || e.ErrorCode != "DISPOSITION_UNAVAILABLE" {
		t.Fatalf("lost refusal code: %v", err)
	}
}
