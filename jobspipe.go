// Package jobspipe is the official Go SDK for the JobsPipe API
// (https://jobspipe.dev): search live job postings from 60+ ATS feeds and
// job boards, and detect the technology stack behind any company domain.
package jobspipe

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// DefaultBaseURL is the production JobsPipe API host.
const DefaultBaseURL = "https://api.jobspipe.dev"

// Client calls the JobsPipe API. Create one with NewClient.
type Client struct {
	// APIKey is the JobsPipe secret key (prefix jp_live_).
	APIKey string
	// BaseURL overrides DefaultBaseURL when set.
	BaseURL string
	// HTTPClient overrides the default 30s-timeout client when set.
	HTTPClient *http.Client
}

// NewClient returns a Client authenticated with apiKey. If apiKey is empty,
// the JOBSPIPE_API_KEY environment variable is used.
func NewClient(apiKey string) *Client {
	if apiKey == "" {
		apiKey = os.Getenv("JOBSPIPE_API_KEY")
	}
	return &Client{
		APIKey:     apiKey,
		BaseURL:    DefaultBaseURL,
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// APIError is a non-2xx response from the JobsPipe API.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("jobspipe: API error %d: %s", e.StatusCode, e.Body)
}

// SearchJobsRequest is the filter body for POST /v1/jobs/search. Zero-value
// fields are omitted from the request.
type SearchJobsRequest struct {
	JobTitleOr                []string `json:"job_title_or,omitempty"`
	JobTitleNot               []string `json:"job_title_not,omitempty"`
	DescriptionOr             []string `json:"description_or,omitempty"`
	DescriptionNot            []string `json:"description_not,omitempty"`
	JobCountryCodeOr          []string `json:"job_country_code_or,omitempty"`
	JobCountryCodeNot         []string `json:"job_country_code_not,omitempty"`
	JobLocationOr             []string `json:"job_location_or,omitempty"`
	JobSeniorityOr            []string `json:"job_seniority_or,omitempty"`
	EmploymentTypeOr          []string `json:"employment_type_or,omitempty"`
	SourceOr                  []string `json:"source_or,omitempty"`
	CompanyNamePartialMatchOr []string `json:"company_name_partial_match_or,omitempty"`
	Remote                    *bool    `json:"remote,omitempty"`
	PostedAtMaxAgeDays        int      `json:"posted_at_max_age_days,omitempty"`
	PostedAtGte               string   `json:"posted_at_gte,omitempty"`
	PostedAtLte               string   `json:"posted_at_lte,omitempty"`
	Limit                     int      `json:"limit,omitempty"`
	IncludeTotalResults       bool     `json:"include_total_results,omitempty"`
}

// Job is one normalized job posting.
type Job struct {
	ID          string  `json:"id"`
	JobTitle    string  `json:"job_title"`
	Company     string  `json:"company"`
	Location    *string `json:"location"`
	CountryCode *string `json:"country_code"`
	Remote      *bool   `json:"remote"`
	Seniority   *string `json:"seniority"`
	DatePosted  *string `json:"date_posted"`
	FinalURL    *string `json:"final_url"`
}

// SearchJobsMetadata describes the result set.
type SearchJobsMetadata struct {
	TotalResults     *int    `json:"total_results"`
	TruncatedResults *int    `json:"truncated_results"`
	NextCursor       *string `json:"next_cursor"`
}

// SearchJobsResponse is the response of POST /v1/jobs/search.
type SearchJobsResponse struct {
	Metadata SearchJobsMetadata `json:"metadata"`
	Data     []Job              `json:"data"`
}

// SearchJobs searches live, normalized job postings.
func (c *Client) SearchJobs(ctx context.Context, req SearchJobsRequest) (*SearchJobsResponse, error) {
	var out SearchJobsResponse
	if err := c.post(ctx, "/v1/jobs/search", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ScanStackRequest is the body for POST /v1/stack/scan.
type ScanStackRequest struct {
	Domain string `json:"domain"`
	Mode   string `json:"mode,omitempty"`
}

// ScanStackResponse is the response of POST /v1/stack/scan. Detected entries
// are loosely typed; see https://docs.jobspipe.dev for the current shape.
type ScanStackResponse struct {
	Domain     string           `json:"domain"`
	ScannedAt  string           `json:"scanned_at"`
	HTTPStatus int              `json:"http_status"`
	RenderPath string           `json:"render_path"`
	Detected   []map[string]any `json:"detected"`
}

// ScanStack detects the technology stack running on a domain.
func (c *Client) ScanStack(ctx context.Context, req ScanStackRequest) (*ScanStackResponse, error) {
	var out ScanStackResponse
	if err := c.post(ctx, "/v1/stack/scan", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) post(ctx context.Context, path string, body, out any) error {
	base := c.BaseURL
	if base == "" {
		base = DefaultBaseURL
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+path, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("User-Agent", "jobspipe-go/0.1.0")
	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{StatusCode: resp.StatusCode, Body: string(data)}
	}
	return json.Unmarshal(data, out)
}
