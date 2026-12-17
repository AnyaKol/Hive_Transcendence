package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
    "gorm.io/gorm"
)

func main() {
	// Connection string (Data Source Name) for PostgreSQL, set by docker-compose.yml
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
        log.Fatal("DATABASE_URL is not set")
	}

	// Create Postgres driver with connection string and get db (type *gorm.DB)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	// Router with the default middleware: request logging and crash recovery
	r := gin.Default()

	// Only nginx (on the Docker network) may set X-Forwarded-For,
	// so c.ClientIP() returns the real user's IP
	if err := r.SetTrustedProxies([]string{"172.16.0.0/12"}); err != nil {
		log.Fatal(err)
	}

	// All REST routes live under /api (nginx forwards /api/ here)
	api := r.Group("/api")

	// Health check: shows that nginx -> backend works
	// Runs every time the /health request is made
	api.GET("/health", func(c *gin.Context) {
		// Get Go's standard database connection that GORM uses underneath
        sqlDB, err := db.DB()
        if err == nil {
            // Ask PostgreSQL to answer
            err = sqlDB.Ping()
        }
        if err != nil {
            c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "database": "unreachable"})
            return
        }
		c.JSON(http.StatusOK, gin.H{"status": "ok", "database": "ok"})
	})

	// Listen on port 8080 inside the container (nginx proxies to backend:8080)
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
