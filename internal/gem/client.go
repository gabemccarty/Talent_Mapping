package gem

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const baseURL = "https://api.gem.com/v0"

type Client struct {
	APIKey     string
	HTTPClient *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		APIKey: strings.TrimSpace(apiKey),
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) do(method, path string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, baseURL+path, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-Key", c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	return c.HTTPClient.Do(req)
}

// CreateCandidate creates one candidate and optionally adds to project. Rate limit 20/s.
func (c *Client) CreateCandidate(r *http.Request, req *CreateCandidateRequest) (*Candidate, error) {
	resp, err := c.doWithContext(r, "POST", "/candidates", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("gem api create candidate: %d %s", resp.StatusCode, string(body))
	}
	var out Candidate
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) doWithContext(req *http.Request, method, path string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(raw)
	}
	httpReq, err := http.NewRequestWithContext(req.Context(), method, baseURL+path, bodyReader)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("X-API-Key", c.APIKey)
	httpReq.Header.Set("Content-Type", "application/json")
	return c.HTTPClient.Do(httpReq)
}

// ListProjectCandidates returns candidate_id and added_at (paginated).
func (c *Client) ListProjectCandidates(ctx *http.Request, projectID string, page, pageSize int) ([]ProjectMembership, error) {
	path := fmt.Sprintf("/projects/%s/candidates?page=%d&page_size=%d", projectID, page, pageSize)
	resp, err := c.doWithContext(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("gem api list project candidates: %d %s", resp.StatusCode, string(body))
	}
	var list []ProjectMembership
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return nil, err
	}
	return list, nil
}

// GetCandidatesByIDs fetches full candidate objects. Max 20 IDs per request.
func (c *Client) GetCandidatesByIDs(ctx *http.Request, ids []string) ([]Candidate, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	if len(ids) > 20 {
		ids = ids[:20]
	}
	path := "/candidates?candidate_ids=" + strings.Join(ids, ",")
	resp, err := c.doWithContext(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("gem api get candidates: %d %s", resp.StatusCode, string(body))
	}
	var list []Candidate
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return nil, err
	}
	return list, nil
}

// ListProjects returns projects the user has write access to (paginated).
func (c *Client) ListProjects(r *http.Request, page, pageSize int) ([]Project, error) {
	path := fmt.Sprintf("/projects?writable_by=me&page=%d&page_size=%d", page, pageSize)
	resp, err := c.doWithContext(r, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("gem api list projects: %d %s", resp.StatusCode, string(body))
	}
	var list []Project
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return nil, err
	}
	return list, nil
}

// ListUsers returns team users (for project owner when creating).
func (c *Client) ListUsers(r *http.Request) ([]User, error) {
	resp, err := c.doWithContext(r, "GET", "/users?page_size=100", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("gem api list users: %d %s", resp.StatusCode, string(body))
	}
	var list []User
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return nil, err
	}
	return list, nil
}

// CreateProject creates a new project and returns it.
func (c *Client) CreateProject(r *http.Request, req *CreateProjectRequest) (*Project, error) {
	resp, err := c.doWithContext(r, "POST", "/projects", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("gem api create project: %d %s", resp.StatusCode, string(body))
	}
	var out Project
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}
