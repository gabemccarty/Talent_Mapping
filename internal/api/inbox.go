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

type inboxEntry struct {
	CSV     string
	Project string
	Expires time.Time
}

var (
	inboxMu   sync.Mutex
	inboxMap  = make(map[string]inboxEntry)
	inboxTTL  = 10 * time.Minute
	inboxSize = 100
)

func init() {
	go func() {
		tick := time.NewTicker(2 * time.Minute)
		for range tick.C {
			inboxMu.Lock()
			now := time.Now()
			for k, v := range inboxMap {
				if v.Expires.Before(now) {
					delete(inboxMap, k)
				}
			}
			inboxMu.Unlock()
		}
	}()
}

// InboxStoreRequest is the body for POST /api/inbox.
type InboxStoreRequest struct {
	CSV     string `json:"csv"`
	Project string `json:"project"`
}

// InboxStore stores CSV + project and returns a one-time token for the app to fetch.
func InboxStore(c *gin.Context) {
	var req InboxStoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	req.CSV = strings.TrimSpace(req.CSV)
	req.Project = strings.TrimSpace(req.Project)
	if req.CSV == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "csv is required"})
		return
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}
	token := hex.EncodeToString(b)
	inboxMu.Lock()
	if len(inboxMap) >= inboxSize {
		// Evict oldest by clearing one random key (simple)
		for k := range inboxMap {
			delete(inboxMap, k)
			break
		}
	}
	inboxMap[token] = inboxEntry{
		CSV:     req.CSV,
		Project: req.Project,
		Expires: time.Now().Add(inboxTTL),
	}
	inboxMu.Unlock()
	c.JSON(http.StatusOK, gin.H{"token": token})
}

// InboxGet returns CSV + project by token (one-time read, then deleted).
func InboxGet(c *gin.Context) {
	token := strings.TrimSpace(c.Query("token"))
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "token is required"})
		return
	}
	inboxMu.Lock()
	entry, ok := inboxMap[token]
	if ok {
		delete(inboxMap, token)
	}
	inboxMu.Unlock()
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "token not found or expired"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"csv": entry.CSV, "project": entry.Project})
}
