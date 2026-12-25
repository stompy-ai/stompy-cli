package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/stompy-ai/stompy-cli/internal/api"
)

func TestUnlockNoArchive(t *testing.T) {
	for _, archived := range []bool{false, true} {
		t.Run(fmt.Sprint(archived), func(t *testing.T) {
			out, requests, err := runCLI(t, replyJSON(200, fmt.Sprintf(`{"topic":"old","archived":%t}`, archived)), "context", "unlock", "old", "--force", "--no-archive", "-p", "example")
			if len(requests) != 1 || requests[0].query.Get("archive") != "false" || requests[0].query.Has("no_archive") {
				t.Errorf("requests: %v", requests)
			}
			if archived {
				if err == nil || !strings.Contains(err.Error(), "archived") || strings.Contains(out, "unlocked") {
					t.Errorf("expected archive warning, got %q %v", out, err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Fill optional fields so omitempty cannot hide a typo in a request.
func probeValue(typ reflect.Type) reflect.Value {
	v := reflect.New(typ).Elem()
	switch typ.Kind() {
	case reflect.Pointer:
		v.Set(reflect.New(typ.Elem()))
		v.Elem().Set(probeValue(typ.Elem()))
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if f := v.Field(i); f.CanSet() {
				f.Set(probeValue(f.Type()))
			}
		}
	case reflect.Slice:
		v.Set(reflect.Append(v, probeValue(typ.Elem())))
	case reflect.Map:
		v.Set(reflect.MakeMap(typ))
		v.SetMapIndex(probeValue(typ.Key()), probeValue(typ.Elem()))
	case reflect.Interface:
		v.Set(reflect.ValueOf("probe"))
	case reflect.String:
		v.SetString("example")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int64:
		v.SetInt(1)
	case reflect.Float64:
		v.SetFloat(1)
	default:
		panic(typ.String())
	}
	return v
}

type requestFields struct{ Query, Body []string }

// Generated with scripts/openapi_fields.py from the mounted REST app.
// Match literal paths ahead of path parameters, as FastAPI does.
func TestClientFieldsAgainstOpenAPI(t *testing.T) {
	data, err := os.ReadFile("testdata/openapi-fields.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec map[string]requestFields
	if err = json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	// Owner is consumed for every qualified project by request_scope.py
	// before router dispatch. project_route_test.go checks those requests.
	mux := http.NewServeMux()
	for route, fields := range spec {
		mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
			for k := range r.URL.Query() {
				// Single-project board paging is absent from the REST schema.
				// Keep this exact discrepancy visible until the server supports it.
				if route == "GET /projects/{name}/tickets" && k == "offset" && !slices.Contains(fields.Query, k) {
					t.Log("ListTickets offset is ignored on the single-project board")
					continue
				}
				if !slices.Contains(fields.Query, k) {
					t.Errorf("%s unknown query %s", route, k)
				}
			}
			body := map[string]any{}
			if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
				if err := r.ParseMultipartForm(1 << 20); err != nil {
					t.Error(err)
					return
				}
				for k := range r.MultipartForm.File {
					body[k] = true
				}
				for k := range r.MultipartForm.Value {
					body[k] = true
				}
			} else if err := json.NewDecoder(r.Body).Decode(&body); err != nil && err != io.EOF {
				t.Error(route, err)
			}
			for k := range body {
				if !slices.Contains(fields.Body, k) {
					t.Errorf("%s unknown body field %s", route, k)
				}
			}
			fmt.Fprint(w, "{}")
		})
	}
	path := filepath.Join(t.TempDir(), "example.txt")
	if err := os.WriteFile(path, []byte("example"), 0600); err != nil {
		t.Fatal(err)
	}
	client := reflect.TypeOf(&api.Client{})
	for i := 0; i < client.NumMethod(); i++ {
		name := client.Method(i).Name
		switch name {
		case "Do", "Get", "Put", "Patch", "Post", "Delete", "DeleteWithResult":
			continue
		}
		t.Run(name, func(t *testing.T) {
			count := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				count++
				if _, pattern := mux.Handler(r); pattern == "" {
					t.Errorf("missing %s %s", r.Method, r.URL.Path)
					return
				}
				mux.ServeHTTP(w, r)
			}))
			defer server.Close()
			method := reflect.ValueOf(api.NewClient(server.URL, "tok", "dev", false)).MethodByName(name)
			args := make([]reflect.Value, method.Type().NumIn())
			for j := range args {
				args[j] = probeValue(method.Type().In(j))
			}
			switch name {
			case "RevokeAccountKey":
				args[0] = reflect.ValueOf("12345678-1234-1234-1234-123456789abc")
			case "UploadFile":
				args[1] = reflect.ValueOf(path)
			case "RemoveLinkByKind":
				args[3] = reflect.ValueOf("context")
			case "ArchiveTicket":
				args[1] = reflect.ValueOf("archive")
			case "LeaseTicket":
				args[1] = reflect.ValueOf("claim-next")
			case "SearchWith":
				q := url.Values{}
				for _, f := range searchRoute {
					q.Set(f.param, "1")
				}
				args[2] = reflect.ValueOf(q)
			}
			method.Call(args)
			switch name {
			case "ArchiveTicket":
				args[1] = reflect.ValueOf("unarchive")
				method.Call(args)
			case "LeaseTicket":
				for _, action := range []string{"claim", "release"} {
					args[1] = reflect.ValueOf(action)
					args[3] = reflect.ValueOf(api.TicketLeaseRequest{AgentLabel: "probe"})
					method.Call(args)
				}
			}
			if count == 0 {
				t.Error("probe made no request")
			}
		})
	}
	_, reqs, _ := runCLI(t, replyJSON(200, "{}"), "account-key", "create", "Example", "--all", "--secret-only")
	if len(reqs) != 1 {
		t.Fatalf("account-key create requests: %v", reqs)
	}
	r := reqs[0]
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(r.method, r.path+"?"+r.query.Encode(), strings.NewReader(r.body)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("unmatched account-key request: %s %s", r.method, r.path)
	}
}
