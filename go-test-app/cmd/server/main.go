package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"server/internal/handlers"
	"server/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Build-time variables
var (
	Version   = "dev"
	CommitSHA = "unknown"
	BuildEnv  = "development"
)

func main() {
	// Command line flags
	var (
		port        = flag.String("port", "8080", "Server port")
		healthcheck = flag.Bool("healthcheck", false, "Run health check")
	)
	flag.Parse()

	// Health check mode
	if *healthcheck {
		if err := runHealthCheck(*port); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}

	// Print build info
	log.Printf("Starting Go Test App")
	log.Printf("Version: %s", Version)
	log.Printf("Commit: %s", CommitSHA)
	log.Printf("Build Environment: %s", BuildEnv)

	// Setup Gin
	if BuildEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Middleware
	router.Use(middleware.Logger())
	router.Use(middleware.Recovery())
	router.Use(middleware.CORS())

	// Handlers
	h := handlers.New(Version, CommitSHA, BuildEnv)

	// Routes
	api := router.Group("/api/v1")
	{
		api.GET("/health", h.Health)
		api.GET("/info", h.Info)
		api.GET("/metrics", gin.WrapH(promhttp.Handler()))
		api.POST("/echo", h.Echo)
		api.GET("/time", h.Time)
	}

	router.GET("/", h.Root)
	router.GET("/health", h.Health) // Also available at root level

	// Server configuration
	srv := &http.Server{
		Addr:         ":" + *port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Server starting on port %s", *port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}

func runHealthCheck(port string) error {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://localhost:%s/health", port))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed with status: %d", resp.StatusCode)
	}

	return nil
}
