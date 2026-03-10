package api

import (
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const suggestStateFile = "/tmp/talent-mapping-suggest-state.json"
const suggestRotationDays = 30

var (
	suggestMu     sync.Mutex
	companies     []string
	lastSearched  map[string]time.Time
	lastSearchedLoaded bool
)

func init() {
	loadCompanyList()
}

func loadCompanyList() {
	s := os.Getenv("TALENT_MAPPING_COMPANIES")
	if s != "" {
		parts := strings.Split(s, ",")
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				companies = append(companies, p)
			}
		}
	}
	if len(companies) == 0 {
		companies = []string{
			"Tesla", "Meta", "Google", "Apple", "Amazon", "Microsoft", "Netflix", "Nvidia",
			"Salesforce", "Adobe", "Oracle", "Intel", "AMD", "Qualcomm", "Stripe", "Airbnb",
			"Uber", "Lyft", "Rivian", "Waymo", "Cruise", "Aurora", "Zoox",
		}
	}
}

func loadLastSearched() {
	suggestMu.Lock()
	defer suggestMu.Unlock()
	if lastSearchedLoaded {
		return
	}
	lastSearched = make(map[string]time.Time)
	data, err := os.ReadFile(suggestStateFile)
	if err != nil {
		lastSearchedLoaded = true
		return
	}
	// Simple format: line per "company\tdate"
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		idx := strings.Index(line, "\t")
		if idx < 0 {
			continue
		}
		company := strings.TrimSpace(line[:idx])
		dateStr := strings.TrimSpace(line[idx+1:])
		t, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			continue
		}
		lastSearched[company] = t
	}
	lastSearchedLoaded = true
}

// saveLastSearched writes state to file. Caller must hold suggestMu.
func saveLastSearched() {
	var lines []string
	for company, t := range lastSearched {
		lines = append(lines, company+"\t"+t.Format("2006-01-02"))
	}
	sort.Strings(lines)
	body := strings.Join(lines, "\n")
	dir := filepath.Dir(suggestStateFile)
	_ = os.MkdirAll(dir, 0755)
	_ = os.WriteFile(suggestStateFile, []byte(body), 0600)
}

// SuggestCompany returns a company to suggest for today's RocketReach search.
// Prefers companies not searched in the last 30 days; if all have been searched, suggests the one searched longest ago.
func SuggestCompany(c *gin.Context) {
	loadLastSearched()
	suggestMu.Lock()
	defer suggestMu.Unlock()

	now := time.Now().UTC()
	cutoff := now.AddDate(0, 0, -suggestRotationDays)

	// Prefer: not in lastSearched or lastSearched before cutoff
	var next string
	for _, company := range companies {
		t, ok := lastSearched[company]
		if !ok || t.Before(cutoff) {
			next = company
			break
		}
	}
	if next == "" {
		// All searched within 30 days; pick the one searched longest ago (restart from top of rotation)
		var oldest time.Time
		for _, company := range companies {
			t := lastSearched[company]
			if oldest.IsZero() || t.Before(oldest) {
				oldest = t
				next = company
			}
		}
	}
	if next == "" {
		next = companies[0]
	}
	c.JSON(http.StatusOK, gin.H{
		"company": next,
		"reason":  "Next in rotation (refresh talent map data)",
	})
}

// RecordSearchedRequest is the body for POST /api/searched.
type RecordSearchedRequest struct {
	Company string `json:"company"`
}

// RecordSearched records that the user searched this company today (resets 30-day rotation for that company).
func RecordSearched(c *gin.Context) {
	var req RecordSearchedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	company := strings.TrimSpace(req.Company)
	if company == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company is required"})
		return
	}
	loadLastSearched()
	suggestMu.Lock()
	if lastSearched == nil {
		lastSearched = make(map[string]time.Time)
	}
	lastSearched[company] = time.Now().UTC()
	saveLastSearched()
	suggestMu.Unlock()
	c.JSON(http.StatusOK, gin.H{"ok": true, "company": company})
}
