package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"

	"talent-mapping-product/internal/api"
	"talent-mapping-product/internal/store"

	"github.com/gin-gonic/gin"
)

//go:embed static
var staticEmbed embed.FS

func main() {
	r := gin.Default()
	r.RedirectTrailingSlash = false
	r.RedirectFixedPath = false

	// CORS for extension or other origins calling the API
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, X-Gem-Api-Key")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	apiGroup := r.Group("/api")
	{
		apiGroup.POST("/pipeline/send", api.SendToGem)
		apiGroup.GET("/gem/pull", api.PullFromGem)
		apiGroup.GET("/gem/projects", api.ListGemProjects)
		apiGroup.POST("/gem/projects", api.CreateGemProject)
		apiGroup.GET("/gem/project-by-name", api.GetOrCreateProjectByName)
		apiGroup.POST("/inbox", api.InboxStore)
		apiGroup.GET("/inbox", api.InboxGet)
		apiGroup.POST("/enriched-batch", api.EnrichedBatchStore)
		apiGroup.GET("/enriched-batch", api.EnrichedBatchGet)
		apiGroup.POST("/enriched-batch/merge", api.EnrichedBatchMerge)
		apiGroup.POST("/maps", api.MapsSave)
		apiGroup.GET("/maps/list", api.MapsList)
		apiGroup.GET("/maps/:slug/count", api.MapsGetCount)
		apiGroup.POST("/maps/:slug/append", api.MapsAppend)
		apiGroup.PATCH("/maps/:slug/start-enrichment", api.MapsStartEnrichment)
		apiGroup.PATCH("/maps/:slug/complete", api.MapsComplete)
		apiGroup.PATCH("/maps/:slug/add-to-list", api.MapsAddToList)
		apiGroup.GET("/maps/:slug", api.MapsGet)
		apiGroup.GET("/suggest-company", api.SuggestCompany)
		apiGroup.POST("/searched", api.RecordSearched)
		apiGroup.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})
	}

	// Serve embedded static files (Talent Map + Gem UI) — read bytes and send 200 only (no redirects)
	subFS, err := fs.Sub(staticEmbed, "static")
	if err != nil {
		log.Fatal("static embed:", err)
	}
	contentTypes := map[string]string{
		".html": "text/html; charset=utf-8",
		".js":   "application/javascript; charset=utf-8",
		".css":  "text/css; charset=utf-8",
		".svg":  "image/svg+xml",
	}
	serveStatic := func(c *gin.Context, path string) {
		if path == "" || strings.Contains(path, "..") {
			c.AbortWithStatus(http.StatusBadRequest)
			return
		}
		data, err := fs.ReadFile(subFS, path)
		if err != nil {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		ct := "application/octet-stream"
		for ext, mime := range contentTypes {
			if strings.HasSuffix(path, ext) {
				ct = mime
				break
			}
		}
		c.Data(http.StatusOK, ct, data)
	}
	r.GET("/", func(c *gin.Context) {
		serveStatic(c, "index.html")
	})
	r.NoRoute(func(c *gin.Context) {
		path := strings.TrimPrefix(c.Request.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		serveStatic(c, path)
	})

	// Initialize MySQL if MYSQL_* env vars are set (Cloud Run with enable_mysql = true)
	if err := store.EnsureDB(context.Background()); err != nil {
		log.Printf("Store EnsureDB (MySQL): %v", err)
	}
	if store.HasDB() {
		log.Printf("Database connected")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000" // local dev; apps platform sets PORT=8080 when deployed
	}
	log.Printf("Talent Map server on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
