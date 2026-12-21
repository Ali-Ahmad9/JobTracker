package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestStore() *Store {
	return &Store{
		nextID:         1,
		applicationMap: make(map[int]Application),
	}
}

func TestGetApplicationsHandler(t *testing.T) {
	store := newTestStore()
	store.Create(Application{Role: "Engineer", Company: "Example"})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/applications", nil)
	getApplicationsHandler(store).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	var applications []Application
	if err := json.NewDecoder(recorder.Body).Decode(&applications); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(applications) != 1 {
		t.Fatalf("got %d applications, want 1", len(applications))
	}
	if applications[0].Role != "Engineer" || applications[0].Company != "Example" {
		t.Errorf("application = %+v, want Engineer at Example", applications[0])
	}
}

func TestGetApplicationByIDHandler(t *testing.T) {
	t.Run("found", func(t *testing.T) {
		store := newTestStore()
		created := store.Create(Application{Role: "Engineer"})

		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/api/applications/1", nil)
		request.SetPathValue("id", "1")
		getApplicationByIDHandler(store).ServeHTTP(recorder, request)

		if recorder.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
		}

		var got Application
		if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if got.ID != created.ID || got.Role != created.Role {
			t.Errorf("application = %+v, want %+v", got, created)
		}
	})

	for _, test := range []struct {
		name string
		id   string
		want int
	}{
		{name: "invalid id", id: "nope", want: http.StatusBadRequest},
		{name: "missing application", id: "42", want: http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/api/applications/"+test.id, nil)
			request.SetPathValue("id", test.id)
			getApplicationByIDHandler(newTestStore()).ServeHTTP(recorder, request)

			if recorder.Code != test.want {
				t.Errorf("status = %d, want %d", recorder.Code, test.want)
			}
		})
	}
}

func TestCreateApplicationHandler(t *testing.T) {
	for _, test := range []struct {
		name string
		body string
		want int
	}{
		{
			name: "created",
			body: `{"role":"Engineer","company":"Example","status":"applied"}`,
			want: http.StatusCreated,
		},
		{
			name: "invalid json",
			body: `{"role":`,
			want: http.StatusBadRequest,
		},
		{
			name: "missing role",
			body: `{"company":"Example","status":"applied"}`,
			want: http.StatusBadRequest,
		},
		{
			name: "missing company",
			body: `{"role":"Engineer","status":"applied"}`,
			want: http.StatusBadRequest,
		},
		{
			name: "invalid status",
			body: `{"role":"Engineer","company":"Example","status":"unknown"}`,
			want: http.StatusBadRequest,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := newTestStore()
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/api/applications", strings.NewReader(test.body))
			createApplicationHandler(store).ServeHTTP(recorder, request)

			if recorder.Code != test.want {
				t.Fatalf("status = %d, want %d; body = %s", recorder.Code, test.want, recorder.Body)
			}
			if test.want != http.StatusCreated {
				if len(store.GetAll()) != 0 {
					t.Errorf("invalid request created an application")
				}
				return
			}

			var got Application
			if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got.ID != 1 || got.Role != "Engineer" || got.Company != "Example" {
				t.Errorf("application = %+v, want created Engineer at Example", got)
			}
			if got.AppliedAt.IsZero() {
				t.Error("AppliedAt was not set")
			}
		})
	}
}

func TestUpdateApplicationHandler(t *testing.T) {
	store := newTestStore()
	originalAppliedAt := time.Date(2024, time.January, 2, 3, 4, 5, 0, time.UTC)
	created := store.Create(Application{
		Role:      "Engineer",
		Status:    "applied",
		AppliedAt: originalAppliedAt,
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPut,
		"/api/applications/1",
		strings.NewReader(`{"id":99,"role":"Senior Engineer","status":"interviewing"}`),
	)
	request.SetPathValue("id", "1")
	updateApplicationHandler(store).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", recorder.Code, http.StatusOK, recorder.Body)
	}

	var got Application
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.ID != created.ID || got.Role != "Senior Engineer" || got.Status != "interviewing" {
		t.Errorf("application = %+v, want updated fields with ID %d", got, created.ID)
	}
	if !got.AppliedAt.Equal(originalAppliedAt) {
		t.Errorf("AppliedAt = %v, want preserved timestamp %v", got.AppliedAt, originalAppliedAt)
	}
}

func TestDeleteApplicationHandler(t *testing.T) {
	t.Run("deleted", func(t *testing.T) {
		store := newTestStore()
		store.Create(Application{Role: "Engineer"})

		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodDelete, "/api/applications/1", nil)
		request.SetPathValue("id", "1")
		deleteApplicationHandler(store).ServeHTTP(recorder, request)

		if recorder.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
		}
		if len(store.GetAll()) != 0 {
			t.Error("application was not deleted")
		}
	})

	t.Run("not found", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodDelete, "/api/applications/42", nil)
		request.SetPathValue("id", "42")
		deleteApplicationHandler(newTestStore()).ServeHTTP(recorder, request)

		if recorder.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d", recorder.Code, http.StatusNotFound)
		}
	})
}
