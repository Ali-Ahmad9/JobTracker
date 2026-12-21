package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestStore() *Store {
	return NewStore()
}

func TestCreateApplicationValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "invalid json", body: `{"role":`},
		{name: "missing role", body: `{"company":"Example","status":"applied"}`},
		{name: "missing company", body: `{"role":"Engineer","status":"applied"}`},
		{name: "invalid status", body: `{"role":"Engineer","company":"Example","status":"unknown"}`},
		{name: "unknown field", body: `{"role":"Engineer","company":"Example","status":"applied","compnay":"Example"}`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := newTestStore()
			request := httptest.NewRequest(http.MethodPost, "/api/applications", strings.NewReader(test.body))
			recorder := httptest.NewRecorder()

			(&API{store: store}).routes().ServeHTTP(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body = %s", recorder.Code, http.StatusBadRequest, recorder.Body)
			}
			applications, err := store.List(context.Background())
			if err != nil {
				t.Fatalf("list applications: %v", err)
			}
			if len(applications) != 0 {
				t.Errorf("invalid request created %d applications", len(applications))
			}
		})
	}
}

func TestApplicationRoutesReturnNotFound(t *testing.T) {
	handler := (&API{store: newTestStore()}).routes()
	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{name: "get", method: http.MethodGet, path: "/api/applications/42"},
		{
			name:   "update",
			method: http.MethodPut,
			path:   "/api/applications/42",
			body:   `{"role":"Engineer","company":"Example","status":"applied"}`,
		},
		{name: "delete", method: http.MethodDelete, path: "/api/applications/42"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusNotFound {
				t.Errorf("status = %d, want %d; body = %s", recorder.Code, http.StatusNotFound, recorder.Body)
			}
		})
	}
}

func TestApplicationRoutesRejectInvalidIDs(t *testing.T) {
	handler := (&API{store: newTestStore()}).routes()
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			body := ""
			if method == http.MethodPut {
				body = `{"role":"Engineer","company":"Example","status":"applied"}`
			}
			request := httptest.NewRequest(method, "/api/applications/not-an-id", strings.NewReader(body))
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d; body = %s", recorder.Code, http.StatusBadRequest, recorder.Body)
			}
		})
	}
}
