package api

import (
	"net/http"
	"strings"

	"talent-mapping-product/internal/store"

	"github.com/gin-gonic/gin"
)

// appBaseURL returns the app root URL (including subpath) so map links work when app is at e.g. /talent-map/.
func appBaseURL(c *gin.Context) string {
	scheme := c.Request.URL.Scheme
	if scheme == "" {
		if c.Request.TLS != nil {
			scheme = "https"
		} else {
			scheme = "http"
		}
	}
	host := c.Request.Host
	if host == "" {
		return ""
	}
	base := scheme + "://" + host
	path := c.Request.URL.Path
	if i := strings.Index(path, "/api"); i > 0 {
		base += strings.TrimSuffix(path[:i], "/")
	}
	return base
}

// MapsSaveRequest is the body for POST /api/maps.
type MapsSaveRequest struct {
	CompanyName string          `json:"company_name"`
	Slug        string          `json:"slug,omitempty"`
	Profiles    []store.Profile `json:"profiles"`
	DataVersion int             `json:"data_version,omitempty"`
}

// MapsSave saves a talent map to the database and returns shareable link info.
func MapsSave(c *gin.Context) {
	if !store.HasDB() {
		msg := "Persistence not configured. Set DATABASE_URL to enable saving and sharing maps."
		if s := store.DBStatus(); s != "" {
			msg = msg + " (" + s + ")"
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": msg})
		return
	}
	var req MapsSaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	companyName := strings.TrimSpace(req.CompanyName)
	if companyName == "" {
		companyName = "Enriched from LinkedIn"
	}
	if len(req.Profiles) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "profiles array required"})
		return
	}
	dataVer := req.DataVersion
	if dataVer < 1 {
		dataVer = 2
	}
	id, slug, err := store.SaveMap(c.Request.Context(), companyName, strings.TrimSpace(req.Slug), req.Profiles, dataVer)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	base := appBaseURL(c)
	if base == "" {
		base = "http://localhost:3000"
	}
	c.JSON(http.StatusOK, gin.H{
		"id":           id,
		"slug":         slug,
		"company_name": companyName,
		"url":          base + "/?map=" + slug,
	})
}

// MapsList returns all saved maps with profile counts (GET /api/maps/list). Use to verify DB has stored enrichments.
func MapsList(c *gin.Context) {
	if !store.HasDB() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Persistence not configured. Set DATABASE_URL (or MySQL env vars) to store maps.",
			"maps":  []interface{}{},
		})
		return
	}
	list, err := store.ListMaps(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"maps": list})
}

// MapsGetCount returns only profile count for a slug (GET /api/maps/:slug/count). Used by extension resume to avoid loading 2000+ profiles.
func MapsGetCount(c *gin.Context) {
	if !store.HasDB() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Persistence not configured."})
		return
	}
	slug := strings.TrimSpace(c.Param("slug"))
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "slug required"})
		return
	}
	n, err := store.GetMapProfileCount(c.Request.Context(), slug)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"slug": slug, "profile_count": n})
}

// MapsAppendRequest is the body for POST /api/maps/:slug/append.
type MapsAppendRequest struct {
	Profiles []store.Profile `json:"profiles"`
}

// MapsAppend appends profiles to an existing map (or creates it). Used by extension for incremental save to avoid huge payloads.
func MapsAppend(c *gin.Context) {
	if !store.HasDB() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Persistence not configured."})
		return
	}
	slug := strings.TrimSpace(c.Param("slug"))
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "slug required"})
		return
	}
	var req MapsAppendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if len(req.Profiles) == 0 {
		c.JSON(http.StatusOK, gin.H{"slug": slug, "appended": 0})
		return
	}
	if err := store.AppendProfilesToMap(c.Request.Context(), slug, req.Profiles); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"slug": slug, "appended": len(req.Profiles)})
}

// MapsStartEnrichment sets the map's company_name to "Enrichment in progress" so the UI does not show "complete" until PATCH .../complete is called.
func MapsStartEnrichment(c *gin.Context) {
	if !store.HasDB() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Persistence not configured."})
		return
	}
	slug := strings.TrimSpace(c.Param("slug"))
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "slug required"})
		return
	}
	if err := store.StartEnrichment(c.Request.Context(), slug); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"slug": slug, "company_name": "Enrichment in progress"})
}

// MapsCompleteRequest is the body for PATCH /api/maps/:slug/complete.
type MapsCompleteRequest struct {
	CompanyName string `json:"company_name"`
}

// MapsComplete marks a map as complete (e.g. "Enriched from LinkedIn") without sending full profile list.
func MapsComplete(c *gin.Context) {
	if !store.HasDB() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Persistence not configured."})
		return
	}
	slug := strings.TrimSpace(c.Param("slug"))
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "slug required"})
		return
	}
	var req MapsCompleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req.CompanyName = "Enriched from LinkedIn"
	}
	companyName := strings.TrimSpace(req.CompanyName)
	if companyName == "" {
		companyName = "Enriched from LinkedIn"
	}
	if err := store.CompleteMap(c.Request.Context(), slug, companyName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	_ = store.SetMapInList(c.Request.Context(), slug, true)
	base := appBaseURL(c)
	if base == "" {
		base = "http://localhost:3000"
	}
	c.JSON(http.StatusOK, gin.H{
		"slug":         slug,
		"company_name": companyName,
		"url":          base + "/?map=" + slug,
	})
}

// MapsAddToListRequest is the optional body for PATCH /api/maps/:slug/add-to-list.
type MapsAddToListRequest struct {
	CompanyName string `json:"company_name"`
}

// MapsAddToList marks a map as "in talent map list" so it appears in the landing-page dropdown (PATCH /api/maps/:slug/add-to-list).
// If the request body includes company_name, the map's title is updated so the dropdown shows e.g. "Wayve Talent Map".
func MapsAddToList(c *gin.Context) {
	if !store.HasDB() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Persistence not configured."})
		return
	}
	slug := strings.TrimSpace(c.Param("slug"))
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "slug required"})
		return
	}
	var req MapsAddToListRequest
	_ = c.ShouldBindJSON(&req)
	if name := strings.TrimSpace(req.CompanyName); name != "" {
		_ = store.UpdateMapCompanyName(c.Request.Context(), slug, name)
	}
	if err := store.SetMapInList(c.Request.Context(), slug, true); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"slug": slug, "in_talent_map_list": true})
}

// MapsGet returns a saved talent map by slug (GET /api/maps/:slug).
func MapsGet(c *gin.Context) {
	if !store.HasDB() {
		msg := "Persistence not configured. Set DATABASE_URL to load saved maps."
		if s := store.DBStatus(); s != "" {
			msg = msg + " (" + s + ")"
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": msg})
		return
	}
	slug := strings.TrimSpace(c.Param("slug"))
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "slug required"})
		return
	}
	m, err := store.GetMapBySlug(c.Request.Context(), slug)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if m == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "map not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id":           m.ID,
		"slug":         m.Slug,
		"company_name": m.CompanyName,
		"profiles":     m.Profiles,
		"data_version": m.DataVersion,
		"created_at":   m.CreatedAt,
	})
}
