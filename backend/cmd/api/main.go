package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/scam-buster/backend/internal/handlers"
	"github.com/scam-buster/backend/internal/middleware"
	"github.com/scam-buster/backend/internal/repository"
	"github.com/scam-buster/backend/internal/service"
	"github.com/scam-buster/backend/internal/utils"
)

func main() {
	config := utils.LoadConfig()

	migrationRunner := utils.NewMigrationRunner(&config.Database, "./migrations")
	if err := migrationRunner.Up(); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	db, err := utils.ConnectDatabase(&config.Database)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	repo := repository.NewRepository(db)

	typosquattingService := service.NewTyposquattingService(repo)
	redirectService := service.NewRedirectService()
	vtService := service.NewVirusTotalService(config.API.VirusTotalKey)
	gsbService := service.NewSafeBrowsingService(config.API.SafeBrowsingKey)

	scanService := service.NewScanService(&service.ScanServiceConfig{
		Repo:                 repo,
		TyposquattingService: typosquattingService,
		RedirectService:      redirectService,
		VirusTotalService:    vtService,
		SafeBrowsingService:  gsbService,
		CacheTTLHours:        config.Scan.CacheTTLHours,
		MaxRedirects:         config.Scan.MaxRedirects,
	})

	if config.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	rateLimiter := middleware.NewRateLimiter(middleware.RateLimiterConfig{
		RequestsPerMinute: config.RateLimiter.RequestsPerMinute,
		CleanupInterval:   5 * time.Minute,
	})

	router := gin.Default()

	router.Use(corsMiddleware())

	scanHandler := handlers.NewScanHandler(scanService)

	v1 := router.Group("/api/v1")
	{
		v1.GET("/health", scanHandler.HealthCheck)
		v1.POST("/scan", rateLimiter.Middleware(), scanHandler.ScanURL)
	}

	srv := &http.Server{
		Addr:         ":" + config.Server.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Server starting on port %s", config.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server start failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Server shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Shutdown failed: %v", err)
	}

	rateLimiter.Stop()

	sqlDB, err := db.DB()
	if err == nil {
		sqlDB.Close()
	}

	log.Println("Server stopped")
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
