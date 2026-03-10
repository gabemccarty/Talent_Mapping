package api

import (
	"net/http"
	"strings"
	"time"

	"talent-mapping-product/internal/csv"
	"talent-mapping-product/internal/gem"
	"talent-mapping-product/internal/secrets"

	"github.com/gin-gonic/gin"
)

// SendToGemRequest is the body for POST /api/pipeline/send.
type SendToGemRequest struct {
	CSV          string `json:"csv"`
	GemAPIKey    string `json:"gem_api_key,omitempty"`
	GemProjectID string `json:"gem_project_id"`
}

// SendToGemResponse is the response after pushing candidates to Gem.
type SendToGemResponse struct {
	Created int    `json:"created"`
	Message string `json:"message"`
}

// SendToGem parses CSV, creates candidates in Gem with project_ids and autofill.
func SendToGem(c *gin.Context) {
	var req SendToGemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body: " + err.Error()})
		return
	}
	req.CSV = strings.TrimSpace(req.CSV)
	req.GemProjectID = strings.TrimSpace(req.GemProjectID)
	if req.CSV == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "csv is required"})
		return
	}
	if req.GemProjectID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "gem_project_id is required"})
		return
	}

	apiKey := req.GemAPIKey
	if apiKey == "" {
		apiKey = c.GetHeader("X-Gem-Api-Key")
	}
	if apiKey == "" {
		var err error
		apiKey, err = secrets.GetGemAPIKey(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	rows, err := csv.ParseRocketReach(req.CSV)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid csv: " + err.Error()})
		return
	}
	if len(rows) == 0 {
		c.JSON(http.StatusOK, SendToGemResponse{Created: 0, Message: "no rows to import"})
		return
	}

	client := gem.NewClient(apiKey)
	projectIDs := []string{req.GemProjectID}
	created := 0
	// Gem rate limit 20/s; we do 10/s to be safe
	throttle := time.NewTicker(100 * time.Millisecond)
	defer throttle.Stop()
	for _, row := range rows {
		handle := csv.LinkedInHandle(row.LinkedInURL)
		if handle == "" {
			continue
		}
		first, last := splitName(row.Name)
		createReq := &gem.CreateCandidateRequest{
			FirstName:      first,
			LastName:       last,
			LinkedInHandle: handle,
			Title:          row.Title,
			Company:        row.Company,
			ProjectIDs:     projectIDs,
			Autofill:       true,
		}
		_, err := client.CreateCandidate(c.Request, createReq)
		if err != nil {
			// Duplicate (400) we can skip; other errors we report
			if strings.Contains(err.Error(), "400") && strings.Contains(err.Error(), "duplicate") {
				continue
			}
			c.JSON(http.StatusBadGateway, gin.H{"error": "gem create candidate: " + err.Error(), "created_so_far": created})
			return
		}
		created++
		select {
		case <-c.Request.Context().Done():
			c.JSON(http.StatusRequestTimeout, gin.H{"error": "request cancelled", "created_so_far": created})
			return
		case <-throttle.C:
		}
	}

	c.JSON(http.StatusOK, SendToGemResponse{
		Created: created,
		Message: "Candidates sent to Gem. Enrichment usually takes 2–5 min. Use \"Load from Gem\" when ready.",
	})
}

func splitName(name string) (first, last string) {
	name = strings.TrimSpace(name)
	idx := strings.Index(name, " ")
	if idx <= 0 {
		return name, ""
	}
	return name[:idx], strings.TrimSpace(name[idx+1:])
}

// PullFromGemRequest is query for GET /api/gem/pull.
type PullFromGemRequest struct {
	ProjectID string `form:"project_id"`
	APIKey    string `form:"gem_api_key"` // optional if from secret
}

// ListGemProjects returns projects the user can write to (for dropdown).
func ListGemProjects(c *gin.Context) {
	apiKey := c.Query("gem_api_key")
	if apiKey == "" {
		apiKey = c.GetHeader("X-Gem-Api-Key")
	}
	if apiKey == "" {
		var err error
		apiKey, err = secrets.GetGemAPIKey(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	client := gem.NewClient(apiKey)
	var all []gem.Project
	page := 1
	for {
		list, err := client.ListProjects(c.Request, page, 100)
		if err != nil {
			msg := "gem list projects: " + err.Error()
			if strings.Contains(err.Error(), "403") || strings.Contains(err.Error(), "Forbidden") {
				msg += " Check: Gem API key valid, API access enabled for your account, and key has permission to list projects (Gem Team Settings)."
			}
			c.JSON(http.StatusBadGateway, gin.H{"error": msg})
			return
		}
		for _, p := range list {
			if !p.IsArchived {
				all = append(all, p)
			}
		}
		if len(list) < 100 {
			break
		}
		page++
	}
	c.JSON(http.StatusOK, gin.H{"projects": all})
}

// CreateGemProjectRequest is the body for POST /api/gem/projects.
type CreateGemProjectRequest struct {
	Name   string `json:"name"`
	APIKey string `json:"gem_api_key,omitempty"`
}

// CreateGemProject creates a new Gem project (e.g. "Tesla") and returns it.
func CreateGemProject(c *gin.Context) {
	var req CreateGemProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body: " + err.Error()})
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}
	apiKey := req.APIKey
	if apiKey == "" {
		apiKey = c.GetHeader("X-Gem-Api-Key")
	}
	if apiKey == "" {
		var err error
		apiKey, err = secrets.GetGemAPIKey(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	client := gem.NewClient(apiKey)
	users, err := client.ListUsers(c.Request)
	if err != nil || len(users) == 0 {
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "gem list users: " + err.Error()})
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": "no Gem users found for project owner"})
		return
	}
	createReq := &gem.CreateProjectRequest{
		UserID:      users[0].ID,
		Name:        req.Name,
		PrivacyType: "personal",
	}
	proj, err := client.CreateProject(c.Request, createReq)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "gem create project: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"project": proj})
}

// GetOrCreateProjectByName finds a Gem project by name (case-insensitive) or creates one. Query: name=.
func GetOrCreateProjectByName(c *gin.Context) {
	name := strings.TrimSpace(c.Query("name"))
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required (query: name=CompanyName)"})
		return
	}
	apiKey := c.Query("gem_api_key")
	if apiKey == "" {
		apiKey = c.GetHeader("X-Gem-Api-Key")
	}
	if apiKey == "" {
		var err error
		apiKey, err = secrets.GetGemAPIKey(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	client := gem.NewClient(apiKey)
	// List projects and find by name (case-insensitive)
	page := 1
	for {
		list, err := client.ListProjects(c.Request, page, 100)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "gem list projects: " + err.Error()})
			return
		}
		for _, p := range list {
			if !p.IsArchived && strings.EqualFold(strings.TrimSpace(p.Name), name) {
				c.JSON(http.StatusOK, gin.H{"project": &p, "existing": true})
				return
			}
		}
		if len(list) < 100 {
			break
		}
		page++
	}
	// Not found: create
	users, err := client.ListUsers(c.Request)
	if err != nil || len(users) == 0 {
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "gem list users: " + err.Error()})
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": "no Gem users found for project owner"})
		return
	}
	createReq := &gem.CreateProjectRequest{
		UserID:      users[0].ID,
		Name:        name,
		PrivacyType: "personal",
	}
	proj, err := client.CreateProject(c.Request, createReq)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "gem create project: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"project": proj, "existing": false})
}

// PullFromGem returns all candidates in the project as JSON (frontend builds CSV for the map).
func PullFromGem(c *gin.Context) {
	projectID := strings.TrimSpace(c.Query("project_id"))
	if projectID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "project_id is required"})
		return
	}

	apiKey := c.Query("gem_api_key")
	if apiKey == "" {
		apiKey = c.GetHeader("X-Gem-Api-Key")
	}
	if apiKey == "" {
		var err error
		apiKey, err = secrets.GetGemAPIKey(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	client := gem.NewClient(apiKey)
	var allIDs []string
	page := 1
	pageSize := 100
	for {
		members, err := client.ListProjectCandidates(c.Request, projectID, page, pageSize)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "gem list project candidates: " + err.Error()})
			return
		}
		for _, m := range members {
			allIDs = append(allIDs, m.CandidateID)
		}
		if len(members) < pageSize {
			break
		}
		page++
	}

	var candidates []gem.Candidate
	for i := 0; i < len(allIDs); i += 20 {
		end := i + 20
		if end > len(allIDs) {
			end = len(allIDs)
		}
		batch := allIDs[i:end]
		list, err := client.GetCandidatesByIDs(c.Request, batch)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "gem get candidates: " + err.Error()})
			return
		}
		candidates = append(candidates, list...)
	}

	c.JSON(http.StatusOK, gin.H{"candidates": candidates})
}
