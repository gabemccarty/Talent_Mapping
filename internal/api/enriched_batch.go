package api

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// EnrichedProfile is one profile's extracted data (from LinkedIn or other source).
type EnrichedProfile struct {
	LinkedInURL string                 `json:"linkedin_url"`
	Name        string                 `json:"name,omitempty"`
	Headline    string                 `json:"headline,omitempty"`
	Location    string                 `json:"location,omitempty"`
	Title       string                 `json:"title,omitempty"`
	Company     string                 `json:"company,omitempty"`
	About       string                 `json:"about,omitempty"`
	Experience  []EnrichedExperience   `json:"experience,omitempty"`
	Email       string                 `json:"email,omitempty"`
	Notes       string                 `json:"notes,omitempty"`
	Raw         map[string]interface{} `json:"raw,omitempty"`
}

// EnrichedExperience is one experience entry (includes description: teams, orgs, reporting).
type EnrichedExperience struct {
	Title       string `json:"title,omitempty"`
	Company     string `json:"company,omitempty"`
	Duration    string `json:"duration,omitempty"`
	Description string `json:"description,omitempty"`
}

type enrichedBatchEntry struct {
	Profiles []EnrichedProfile
	Expires  time.Time
}

var (
	enrichedMu   sync.Mutex
	enrichedMap  = make(map[string]enrichedBatchEntry)
	enrichedTTL  = 30 * time.Minute
	enrichedSize = 50
)

func initEnrichedCleanup() {
	go func() {
		tick := time.NewTicker(5 * time.Minute)
		for range tick.C {
			enrichedMu.Lock()
			now := time.Now()
			for k, v := range enrichedMap {
				if v.Expires.Before(now) {
					delete(enrichedMap, k)
				}
			}
			enrichedMu.Unlock()
		}
	}()
}

func init() {
	initEnrichedCleanup()
}

// EnrichedBatchStoreRequest is the body for POST /api/enriched-batch.
type EnrichedBatchStoreRequest struct {
	Profiles []EnrichedProfile `json:"profiles"`
}

// EnrichedBatchStore stores enriched profiles and returns a batch ID.
func EnrichedBatchStore(c *gin.Context) {
	var req EnrichedBatchStoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if len(req.Profiles) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "profiles array required"})
		return
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate batch id"})
		return
	}
	batchID := hex.EncodeToString(b)
	enrichedMu.Lock()
	if len(enrichedMap) >= enrichedSize {
		for k := range enrichedMap {
			delete(enrichedMap, k)
			break
		}
	}
	enrichedMap[batchID] = enrichedBatchEntry{
		Profiles: req.Profiles,
		Expires:  time.Now().Add(enrichedTTL),
	}
	enrichedMu.Unlock()
	c.JSON(http.StatusOK, gin.H{"batch_id": batchID})
}

// EnrichedBatchGet returns profiles by batch ID.
func EnrichedBatchGet(c *gin.Context) {
	batchID := strings.TrimSpace(c.Query("batch_id"))
	if batchID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "batch_id required"})
		return
	}
	enrichedMu.Lock()
	entry, ok := enrichedMap[batchID]
	enrichedMu.Unlock()
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "batch not found or expired"})
		return
	}
	// Optional: merge with existing CSV format for frontend
	out := gin.H{"profiles": entry.Profiles}
	if c.Query("format") == "csv" {
		// Simple CSV rows for pasting into the app
		var rows []string
		rows = append(rows, "Name,Title,Company,Location,LinkedIn URL,Headline,About")
		for _, p := range entry.Profiles {
			rows = append(rows, csvRow(
				p.Name, p.Title, p.Company, p.Location, p.LinkedInURL,
				truncate(p.Headline, 200), truncate(p.About, 300),
			))
		}
		out["csv"] = strings.Join(rows, "\n")
	}
	c.JSON(http.StatusOK, out)
}

func csvRow(fields ...string) string {
	for i, s := range fields {
		s = strings.ReplaceAll(s, `"`, `""`)
		if strings.Contains(s, ",") || strings.Contains(s, "\n") {
			fields[i] = `"` + s + `"`
		} else {
			fields[i] = s
		}
	}
	return strings.Join(fields, ",")
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// EnrichedBatchMergeRequest is the body for POST /api/enriched-batch/merge.
// Frontend sends current CSV rows + batch_id; backend returns merged CSV (enriched fields preferred where available).
func EnrichedBatchMerge(c *gin.Context) {
	var req struct {
		BatchID string `json:"batch_id"`
		CSV     string `json:"csv"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	enrichedMu.Lock()
	entry, ok := enrichedMap[req.BatchID]
	enrichedMu.Unlock()
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "batch not found or expired"})
		return
	}
	byURL := make(map[string]EnrichedProfile)
	for _, p := range entry.Profiles {
		u := normalizeLinkedInURL(p.LinkedInURL)
		if u != "" {
			byURL[u] = p
		}
	}
	// Parse CSV and merge
	var result struct {
		MergedCSV string `json:"merged_csv"`
	}
	result.MergedCSV = mergeCSVWithEnriched(req.CSV, byURL)
	c.JSON(http.StatusOK, result)
}

func normalizeLinkedInURL(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if idx := strings.Index(s, "linkedin.com/in/"); idx != -1 {
		slug := s[idx+len("linkedin.com/in/"):]
		if end := strings.IndexAny(slug, "/?#&"); end != -1 {
			slug = slug[:end]
		}
		slug = strings.Trim(slug, "/")
		if slug != "" {
			return "https://www.linkedin.com/in/" + slug
		}
	}
	return s
}

func mergeCSVWithEnriched(csv string, byURL map[string]EnrichedProfile) string {
	lines := strings.Split(strings.ReplaceAll(csv, "\r\n", "\n"), "\n")
	if len(lines) < 2 {
		return csv
	}
	header := lines[0]
	if !strings.Contains(strings.ToLower(header), "linkedin") {
		return csv
	}
	// Find LinkedIn column index
	cols := strings.Split(header, ",")
	liIdx := -1
	for i, c := range cols {
		if strings.Contains(strings.ToLower(c), "linkedin") {
			liIdx = i
			break
		}
	}
	if liIdx < 0 {
		return csv
	}
	out := []string{header}
	for i := 1; i < len(lines); i++ {
		row := lines[i]
		parts := parseCSVLine(row)
		if liIdx < len(parts) {
			u := normalizeLinkedInURL(parts[liIdx])
			if e, ok := byURL[u]; ok {
				// Enrich: prefer name, headline->title, location, etc. if we have more data
				if len(parts) >= 2 && e.Name != "" {
					parts[0] = e.Name
				}
				if len(parts) >= 3 && e.Headline != "" {
					parts[2] = e.Headline
				}
				if len(parts) >= 5 && e.Location != "" {
					parts[4] = e.Location
				}
				row = strings.Join(parts, ",")
			}
		}
		out = append(out, row)
	}
	return strings.Join(out, "\n")
}

func parseCSVLine(line string) []string {
	var parts []string
	var cur strings.Builder
	inQuotes := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '"' {
			inQuotes = !inQuotes
		} else if inQuotes {
			cur.WriteByte(c)
		} else if c == ',' {
			parts = append(parts, strings.TrimSpace(cur.String()))
			cur.Reset()
		} else {
			cur.WriteByte(c)
		}
	}
	parts = append(parts, strings.TrimSpace(cur.String()))
	return parts
}

