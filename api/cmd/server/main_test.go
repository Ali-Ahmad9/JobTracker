package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServerHandlerRoutes(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		want   int
	}{
		{name: "health", method: http.MethodGet, path: "/api/healthz", want: http.StatusOK},
		{name: "list applications", method: http.MethodGet, path: "/api/applications", want: http.StatusOK},
		{name: "get application", method: http.MethodGet, path: "/api/applications/1", want: http.StatusOK},
		{
			name:   "create application",
			method: http.MethodPost,
			path:   "/api/applications",
			body:   `{"role":"Engineer","company":"Example","status":"applied"}`,
			want:   http.StatusCreated,
		},
		{
			name:   "update application",
			method: http.MethodPut,
			path:   "/api/applications/1",
			body:   `{"role":"Senior Engineer","company":"Example","status":"interviewing"}`,
			want:   http.StatusOK,
		},
		{name: "delete application", method: http.MethodDelete, path: "/api/applications/1", want: http.StatusOK},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := newTestStore()
			store.Create(Application{Role: "Engineer", Company: "Example", Status: "applied"})

			request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			recorder := httptest.NewRecorder()
			NewServer(store).handler().ServeHTTP(recorder, request)

			if recorder.Code != test.want {
				t.Errorf("status = %d, want %d; body = %s", recorder.Code, test.want, recorder.Body)
			}
		})
	}
}
