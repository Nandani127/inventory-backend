package main

import (
	"context"
	"fmt"
	migrations "gk-decor/internal/db/migrate"
	"gk-decor/internal/db/queries"
	"gk-decor/internal/routes"
	"log"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	// Initialize the database
	// config.InitDB()

	// Create a new Gin router
	router := gin.Default()

	// Set up CORS middleware to allow requests from all origins
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},                                                                                                            // Allow all origins
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},                                                             // Allow specific methods
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type", "api-secret", "mid", "X-Access-Token", "X-Signature-Token", "X-Mid"}, // Allow specific headers
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	router.Use(gin.Recovery())

	if true {
		fmt.Println("📦 Running database migrations...")
		mctx, cancelMig := context.WithTimeout(context.Background(), 30*time.Second)
		if err := migrations.Up(mctx, os.Getenv("DATABASE_URL")); err != nil {
			cancelMig()
			log.Fatalf("migration failed: %s", err.Error())
		}
		cancelMig()
		fmt.Println("✅ Migrations completed")
	} else {
		fmt.Println("⏭️ Skipping migrations (SkipMigrations=true)")
	}

	// ── Connect to Database ───────────────────────────────────────────────────
	pool, err := queries.ConnectPool()
	if err != nil {
		log.Fatalf("database connection failed: %s", err.Error())
	}
	fmt.Println("✅ Database connected")
	defer func() {
		fmt.Println("🔌 Closing database pool...")
		pool.Close()
		fmt.Println("✅ Database pool closed")
	}()

	routes.SetupRoutes(router, pool)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // local fallback
	}

	// Start the server
	router.Run(":" + port) // Bind server to configured port
}
