package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestAccountKeySelectors(t *testing.T) {
	const picker = `{"projects":[{"name":"foo","address":"foo","ref":"own"},{"name":"foo","address":"@alice/foo","ref":"grant"},{"name":"bar","address":"@bob/bar","ref":"team"},{"name":"pi","address":"pi","ref":"private"}]}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("unexpected mutation")
		}
		switch r.URL.Path {
		case "/account-keys/projects":
			fmt.Fprint(w, picker)
		case "/auth/me":
			fmt.Fprint(w, `{"handle":"carol"}`)
		default:
			t.Error(r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	c := NewClient(server.URL, "tok", "dev", false)
	for _, tc := range []struct {
		name     string
		in, want []string
		hints    []string
	}{
		{"personal", []string{"pi"}, []string{"private"}, nil},
		{"qualified", []string{"alice/foo", "@bob/bar", "@carol/foo"}, []string{"grant", "team", "own"}, nil},
		{"ambiguous", []string{"foo"}, nil, []string{"alice/foo", "carol/foo"}},
		{"hidden", []string{"eve/foo"}, nil, []string{"eve/foo"}},
		{"no-ref", []string{"private"}, nil, nil},
		{"duplicate", []string{"bob/bar", "@bob/bar"}, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			refs, err := c.AccountKeyRefs(tc.in)
			if (err == nil) != (tc.want != nil) || !slices.Equal(refs, tc.want) {
				t.Fatalf("refs=%v err=%v", refs, err)
			}
			for _, hint := range tc.hints {
				if !strings.Contains(err.Error(), hint) {
					t.Errorf("missing %s", hint)
				}
			}
		})
	}
}
