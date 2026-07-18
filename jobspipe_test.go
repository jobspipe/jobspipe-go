package jobspipe

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearchJobs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/jobs/search" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer jp_live_test" {
			t.Fatalf("unexpected auth header %q", got)
		}
		var req SearchJobsRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if len(req.JobTitleOr) != 1 || req.JobTitleOr[0] != "software engineer" {
			t.Fatalf("unexpected request body %+v", req)
		}
		json.NewEncoder(w).Encode(SearchJobsResponse{Data: []Job{{ID: "j1", JobTitle: "Software Engineer", Company: "Acme"}}})
	}))
	defer srv.Close()

	c := NewClient("jp_live_test")
	c.BaseURL = srv.URL
	resp, err := c.SearchJobs(context.Background(), SearchJobsRequest{JobTitleOr: []string{"software engineer"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Data) != 1 || resp.Data[0].Company != "Acme" {
		t.Fatalf("unexpected response %+v", resp)
	}
}

func TestAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"invalid key"}`))
	}))
	defer srv.Close()

	c := NewClient("jp_live_bad")
	c.BaseURL = srv.URL
	_, err := c.ScanStack(context.Background(), ScanStackRequest{Domain: "example.com"})
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %v", err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unexpected status %d", apiErr.StatusCode)
	}
}
