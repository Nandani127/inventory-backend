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

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func initR2Client() *s3.Client {
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			os.Getenv("R2_ACCESS_KEY_ID"),
			os.Getenv("R2_SECRET_ACCESS_KEY"),
			"",
		)),
		config.WithRegion("auto"),
	)
	if err != nil {
		log.Fatal("failed to init R2 client:", err)
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(os.Getenv("R2_ENDPOINT"))
	})

	return client
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	// Initialize the database
	// config.InitDB()

	// Create a new Gin router
	router := gin.Default()

	// Set up CORS middleware to allow requests from all origins
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},                                                             // Allow specific methods
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type", "api-secret", "mid", "X-Access-Token", "X-Signature-Token", "X-Mid"}, // Allow specific headers
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
	}))

	router.Use(gin.Recovery())

	if true {
		fmt.Println("📦 Running database migrations...")
		mctx, cancelMig := context.WithTimeout(context.Background(), 30*time.Second)
		if err := migrations.Up(mctx, "postgres://postgres:Axipays@2025@localhost:5432/gkdecor?sslmode=disable"); err != nil {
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

	s3Client := initR2Client()

	routes.SetupRoutes(router, pool, s3Client)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // local fallback
	}

	// Start the server
	router.Run(":" + port) // Bind server to configured port
}
