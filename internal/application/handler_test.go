package application

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := httptest.NewServer(NewRouter(NewMemoryStore(), logger))
	t.Cleanup(srv.Close)
	return srv
}

func doRequest(t *testing.T, method, url, body string) (*http.Response, []byte) {
	t.Helper()
	var rdr io.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, url, rdr)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	return resp, data
}

func doJSON(t *testing.T, method, url string, payload any) (*http.Response, []byte) {
	t.Helper()
	b, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	return doRequest(t, method, url, string(b))
}

func decodeApplication(t *testing.T, body []byte) Application {
	t.Helper()
	var app Application
	if err := json.Unmarshal(body, &app); err != nil {
		t.Fatalf("decode application: %v (body=%s)", err, body)
	}
	return app
}

func TestHealth(t *testing.T) {
	srv := newTestServer(t)
	resp, body := doRequest(t, http.MethodGet, srv.URL+"/health", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	if !strings.Contains(string(body), `"status":"ok"`) {
		t.Fatalf("body = %s, want status ok", body)
	}
}

func TestEmptyListReturnsArray(t *testing.T) {
	srv := newTestServer(t)
	resp, body := doRequest(t, http.MethodGet, srv.URL+"/applications", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if !strings.Contains(string(body), `"data":[]`) {
		t.Fatalf("body = %s, want data:[] (not null)", body)
	}
	if !strings.Contains(string(body), `"count":0`) {
		t.Fatalf("body = %s, want count:0", body)
	}
}

func TestCreateGetAndList(t *testing.T) {
	srv := newTestServer(t)

	resp, body := doJSON(t, http.MethodPost, srv.URL+"/applications", map[string]any{
		"company": "  Sezzle ",
		"role":    " Software Engineer Intern ",
		"url":     "https://www.linkedin.com/jobs/view/4493666006/",
		"notes":   "Remote, Peru",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, want %d (body=%s)", resp.StatusCode, http.StatusCreated, body)
	}
	if loc := resp.Header.Get("Location"); loc != "/applications/1" {
		t.Fatalf("Location = %q, want /applications/1", loc)
	}
	created := decodeApplication(t, body)
	if created.ID != 1 {
		t.Fatalf("ID = %d, want 1", created.ID)
	}
	if created.Company != "Sezzle" || created.Role != "Software Engineer Intern" {
		t.Fatalf("fields were not trimmed: %+v", created)
	}
	if created.Status != StatusSaved {
		t.Fatalf("default status = %q, want %q", created.Status, StatusSaved)
	}
	if created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
		t.Fatalf("timestamps should be set: %+v", created)
	}

	// Get by ID
	resp, body = doRequest(t, http.MethodGet, srv.URL+"/applications/1", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get status = %d, want 200", resp.StatusCode)
	}
	got := decodeApplication(t, body)
	if got.ID != created.ID || got.Company != created.Company || got.Notes != "Remote, Peru" {
		t.Fatalf("unexpected get response: %+v", got)
	}

	// List
	resp, body = doJSON(t, http.MethodPost, srv.URL+"/applications", map[string]any{
		"company": "Alicorp",
		"role":    "Big Data Intern",
		"status":  StatusApplied,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("second create status = %d, want 201", resp.StatusCode)
	}

	resp, body = doRequest(t, http.MethodGet, srv.URL+"/applications", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d, want 200", resp.StatusCode)
	}
	var listResp struct {
		Data  []Application `json:"data"`
		Count int           `json:"count"`
	}
	if err := json.Unmarshal(body, &listResp); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if listResp.Count != 2 || len(listResp.Data) != 2 {
		t.Fatalf("list count = %d (len %d), want 2", listResp.Count, len(listResp.Data))
	}
	if listResp.Data[0].ID != 1 || listResp.Data[1].ID != 2 {
		t.Fatalf("list should be ordered by id: %+v", listResp.Data)
	}
}

func TestCreateValidation(t *testing.T) {
	srv := newTestServer(t)

	cases := []struct {
		name       string
		body       string
		wantStatus int
		wantFields []string
	}{
		{
			name:       "empty object reports required fields",
			body:       `{}`,
			wantStatus: http.StatusBadRequest,
			wantFields: []string{"company", "role"},
		},
		{
			name:       "invalid status",
			body:       `{"company":"Sezzle","role":"Intern","status":"hired"}`,
			wantStatus: http.StatusBadRequest,
			wantFields: []string{"status"},
		},
		{
			name:       "invalid url",
			body:       `{"company":"Sezzle","role":"Intern","url":"linkedin.com/jobs"}`,
			wantStatus: http.StatusBadRequest,
			wantFields: []string{"url"},
		},
		{
			name:       "unknown field is rejected",
			body:       `{"company":"Sezzle","role":"Intern","salary":100}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "malformed json",
			body:       `{"company":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty body",
			body:       "",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "trailing json is rejected",
			body:       `{"company":"Sezzle","role":"Intern"}{"company":"Other"}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, body := doRequest(t, http.MethodPost, srv.URL+"/applications", tc.body)
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body=%s)", resp.StatusCode, tc.wantStatus, body)
			}
			var errResp struct {
				Error  string            `json:"error"`
				Fields map[string]string `json:"fields"`
			}
			if err := json.Unmarshal(body, &errResp); err != nil {
				t.Fatalf("decode error response: %v (body=%s)", err, body)
			}
			if errResp.Error == "" {
				t.Fatalf("expected non-empty error message, body=%s", body)
			}
			for _, field := range tc.wantFields {
				if _, ok := errResp.Fields[field]; !ok {
					t.Errorf("expected field error for %q, got %v", field, errResp.Fields)
				}
			}
		})
	}
}

func TestUpdateApplication(t *testing.T) {
	srv := newTestServer(t)

	_, body := doJSON(t, http.MethodPost, srv.URL+"/applications", map[string]any{
		"company": "Sezzle",
		"role":    "Software Engineer Intern",
	})
	created := decodeApplication(t, body)

	resp, body := doJSON(t, http.MethodPut, srv.URL+"/applications/1", map[string]any{
		"company": "Sezzle",
		"role":    "Software Engineer Intern",
		"status":  StatusApplied,
		"notes":   "Applied with tailored CV",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update status = %d, want 200 (body=%s)", resp.StatusCode, body)
	}
	updated := decodeApplication(t, body)
	if updated.Status != StatusApplied || updated.Notes != "Applied with tailored CV" {
		t.Fatalf("update not applied: %+v", updated)
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("created_at changed: got %v, want %v", updated.CreatedAt, created.CreatedAt)
	}
	if updated.UpdatedAt.Before(created.UpdatedAt) {
		t.Fatalf("updated_at went backwards: got %v, previous %v", updated.UpdatedAt, created.UpdatedAt)
	}

	// Persisted
	_, body = doRequest(t, http.MethodGet, srv.URL+"/applications/1", "")
	got := decodeApplication(t, body)
	if got.Status != StatusApplied {
		t.Fatalf("GET after update status = %q, want %q", got.Status, StatusApplied)
	}

	// Not found
	resp, _ = doJSON(t, http.MethodPut, srv.URL+"/applications/999", map[string]any{
		"company": "Nobody",
		"role":    "Intern",
	})
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("update missing status = %d, want 404", resp.StatusCode)
	}

	// Invalid ID
	resp, _ = doJSON(t, http.MethodPut, srv.URL+"/applications/abc", map[string]any{
		"company": "Sezzle",
		"role":    "Intern",
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("update invalid id status = %d, want 400", resp.StatusCode)
	}

	// Validation error
	resp, body = doJSON(t, http.MethodPut, srv.URL+"/applications/1", map[string]any{
		"company": "",
		"role":    "Intern",
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("update invalid body status = %d, want 400", resp.StatusCode)
	}
	if !bytes.Contains(body, []byte("validation failed")) {
		t.Fatalf("expected validation error, body=%s", body)
	}
}

func TestDeleteApplication(t *testing.T) {
	srv := newTestServer(t)

	resp, _ := doJSON(t, http.MethodPost, srv.URL+"/applications", map[string]any{
		"company": "Sezzle",
		"role":    "Software Engineer Intern",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, want 201", resp.StatusCode)
	}

	resp, body := doRequest(t, http.MethodDelete, srv.URL+"/applications/1", "")
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status = %d, want 204", resp.StatusCode)
	}
	if len(body) != 0 {
		t.Fatalf("delete should return an empty body, got %q", body)
	}

	resp, _ = doRequest(t, http.MethodGet, srv.URL+"/applications/1", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("get after delete status = %d, want 404", resp.StatusCode)
	}

	resp, _ = doRequest(t, http.MethodDelete, srv.URL+"/applications/1", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("second delete status = %d, want 404", resp.StatusCode)
	}

	resp, _ = doRequest(t, http.MethodDelete, srv.URL+"/applications/abc", "")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("delete invalid id status = %d, want 400", resp.StatusCode)
	}
}

func TestListFilterAndStats(t *testing.T) {
	srv := newTestServer(t)

	seed := []map[string]any{
		{"company": "Sezzle", "role": "Software Engineer Intern"},
		{"company": "Alicorp", "role": "Big Data Intern", "status": "applied"},
		{"company": "BairesDev", "role": "React Junior Developer", "status": "applied"},
	}
	for _, payload := range seed {
		if resp, body := doJSON(t, http.MethodPost, srv.URL+"/applications", payload); resp.StatusCode != http.StatusCreated {
			t.Fatalf("seed create status = %d (body=%s)", resp.StatusCode, body)
		}
	}

	// Filter by status
	resp, body := doRequest(t, http.MethodGet, srv.URL+"/applications?status=applied", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("filter status = %d, want 200", resp.StatusCode)
	}
	var filtered struct {
		Data  []Application `json:"data"`
		Count int           `json:"count"`
	}
	if err := json.Unmarshal(body, &filtered); err != nil {
		t.Fatalf("decode filtered list: %v", err)
	}
	if filtered.Count != 2 {
		t.Fatalf("filtered count = %d, want 2", filtered.Count)
	}
	for _, app := range filtered.Data {
		if app.Status != StatusApplied {
			t.Fatalf("unexpected status in filtered list: %q", app.Status)
		}
	}

	// Invalid filter
	resp, _ = doRequest(t, http.MethodGet, srv.URL+"/applications?status=bogus", "")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid filter status = %d, want 400", resp.StatusCode)
	}

	// Stats
	resp, body = doRequest(t, http.MethodGet, srv.URL+"/stats", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("stats status = %d, want 200", resp.StatusCode)
	}
	var stats struct {
		Total    int            `json:"total"`
		ByStatus map[string]int `json:"by_status"`
	}
	if err := json.Unmarshal(body, &stats); err != nil {
		t.Fatalf("decode stats: %v", err)
	}
	if stats.Total != 3 {
		t.Fatalf("stats total = %d, want 3", stats.Total)
	}
	want := map[string]int{
		StatusSaved:     1,
		StatusApplied:   2,
		StatusInterview: 0,
		StatusOffer:     0,
		StatusRejected:  0,
	}
	for status, n := range want {
		if stats.ByStatus[status] != n {
			t.Errorf("stats[%s] = %d, want %d", status, stats.ByStatus[status], n)
		}
	}
}

func TestMethodNotAllowedAndInvalidID(t *testing.T) {
	srv := newTestServer(t)

	resp, _ := doRequest(t, http.MethodDelete, srv.URL+"/applications", "")
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE /applications status = %d, want 405", resp.StatusCode)
	}

	resp, _ = doRequest(t, http.MethodGet, srv.URL+"/applications/abc", "")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("GET invalid id status = %d, want 400", resp.StatusCode)
	}

	resp, _ = doRequest(t, http.MethodGet, srv.URL+"/applications/999", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("GET missing id status = %d, want 404", resp.StatusCode)
	}
}
