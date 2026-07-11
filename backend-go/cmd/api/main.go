package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"priceboost-backend/internal/api"
	"priceboost-backend/internal/db"
	"priceboost-backend/internal/logger"
)

func init() {
	// Disable HTTP/2 globally for outbound HTTP requests to prevent
	// Cloudflare stream ID errors / GQL fingerprint blocks.
	os.Setenv("GODEBUG", "http2client=0")
}

// CORSMiddleware allows requests from other origins (such as Vue frontend)
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// JSONLoggerMiddleware logs HTTP requests in JSON format for jq support
func JSONLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		end := time.Now()
		latency := end.Sub(start)

		if raw != "" {
			path = path + "?" + raw
		}

		fields := map[string]interface{}{
			"status":     c.Writer.Status(),
			"method":     c.Request.Method,
			"path":       path,
			"ip":         c.ClientIP(),
			"latency_ms": latency.Milliseconds(),
			"user_agent": c.Request.UserAgent(),
		}

		if len(c.Errors) > 0 {
			fields["error"] = c.Errors.String()
			logger.Error("HTTP Request Error", fields)
		} else {
			logger.Info("HTTP Request Completed", fields)
		}
	}
}

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		logger.Warn("No .env file found, relying on system environment variables")
	}

	logger.Info("Starting PriceBoost Backend Service...")

	// 1. Initialize DB Connection and Run Migrations
	_, err := db.InitDB()
	if err != nil {
		logger.Error(fmt.Sprintf("Database initialization failed: %v", err))
		os.Exit(1)
	}

	// Disable Gin's default text logger and startup warnings
	gin.SetMode(gin.ReleaseMode)

	// 2. Setup Gin Router
	r := gin.New()
	r.Use(gin.Recovery()) // Recovery from panics
	r.Use(CORSMiddleware())
	r.Use(JSONLoggerMiddleware())

	// 3. Register Routes
	apiGroup := r.Group("/api")
	{
		// Public Auth Route
		apiGroup.POST("/auth/login", api.LoginHandler)

		// Public Image Proxy Route (to bypass CORS/ORB)
		apiGroup.GET("/proxy-image", api.ProxyImageHandler)

		// Protected Routes Group
		authGroup := apiGroup.Group("")
		authGroup.Use(api.AuthMiddleware())
		{
			authGroup.POST("/session", api.UploadSessionHandler)
			authGroup.GET("/session", api.CheckSessionHandler)
			authGroup.POST("/scrape/search", api.TriggerSearchScrapeHandler)
			authGroup.POST("/scrape/detail", api.TriggerDetailScrapeHandler)
			authGroup.GET("/scrape/status", api.GetScrapeStatusHandler)
			authGroup.GET("/scrape/keywords", api.GetKeywordsHandler)
			authGroup.DELETE("/scrape/keywords/:id", api.DeleteKeywordHandler)
			authGroup.GET("/scrape/batches", api.GetScrapeBatchesHandler)
			authGroup.POST("/scrape/detail/keyword", api.TriggerDetailScrapeByKeywordHandler)
			authGroup.GET("/products", api.GetProductsHandler)
			authGroup.GET("/products/history", api.GetProductHistoryHandler)
			authGroup.POST("/products/:id/re-fetch", api.ReFetchProductDetailsHandler)
			authGroup.GET("/stats", api.GetStatsHandler)
			
			// ML XGBoost Price Recommendation Routes
			authGroup.POST("/ml/optimize", api.TriggerMLOptimizeHandler)
			authGroup.GET("/ml/recommendations", api.GetPriceRecommendationsHandler)
			authGroup.GET("/ml/dataset/download", api.DownloadDatasetHandler)
			authGroup.GET("/ml/correlation", api.GetCorrelationMatrixHandler)

			// User Management Routes (Restricted to Super Admin & Admin)
			userGroup := authGroup.Group("/users")
			userGroup.Use(api.RequireRole("super_admin", "admin"))
			{
				userGroup.GET("", api.ListUsersHandler)
				userGroup.POST("", api.CreateUserHandler)
				userGroup.PUT("/:id", api.UpdateUserHandler)
				userGroup.DELETE("/:id", api.DeleteUserHandler)
			}
		}
	}

	// 4. Run HTTP Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	logger.Info(fmt.Sprintf("Server is running on port %s...", port))
	if err := r.Run(":" + port); err != nil {
		logger.Error(fmt.Sprintf("Server failed to start: %v", err))
		os.Exit(1)
	}
}
