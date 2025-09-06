package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	version   string
	commitSHA string
	buildEnv  string
	startTime time.Time
}

func New(version, commitSHA, buildEnv string) *Handler {
	return &Handler{
		version:   version,
		commitSHA: commitSHA,
		buildEnv:  buildEnv,
		startTime: time.Now(),
	}
}

func (h *Handler) Root(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Welcome to Go Test App for Dagger!",
		"version": h.version,
		"status":  "running",
		"endpoints": []string{
			"/health",
			"/api/v1/info",
			"/api/v1/echo",
			"/api/v1/time",
			"/api/v1/metrics",
		},
	})
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"uptime":    time.Since(h.startTime).String(),
		"version":   h.version,
	})
}

func (h *Handler) Info(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"application": "go-test-app",
		"version":     h.version,
		"commit_sha":  h.commitSHA,
		"build_env":   h.buildEnv,
		"go_version":  "1.21",
		"start_time":  h.startTime.UTC().Format(time.RFC3339),
		"uptime":      time.Since(h.startTime).String(),
	})
}

func (h *Handler) Echo(c *gin.Context) {
	var request struct {
		Message string `json:"message" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid JSON",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"echo":      request.Message,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"reversed":  reverse(request.Message),
	})
}

func (h *Handler) Time(c *gin.Context) {
	now := time.Now().UTC()
	c.JSON(http.StatusOK, gin.H{
		"utc_time":   now.Format(time.RFC3339),
		"unix_time":  now.Unix(),
		"timezone":   "UTC",
		"day":        now.Weekday().String(),
		"formatted":  now.Format("2006-01-02 15:04:05"),
	})
}

func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

