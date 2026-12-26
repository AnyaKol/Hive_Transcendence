package main

import (
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"transcendence/backend/models"
	"transcendence/backend/secure"
)

// JSON body for POST /api/auth/register
// Starts with lowercase "r" because private to the main package
type registerRequest struct {
	Email       string `json:"email" binding:"required,email,max=254"`
	Password    string `json:"password" binding:"required,min=8"`
	DisplayName string `json:"displayName" binding:"required,max=50"`
}

func main() {
	// Connection string (Data Source Name) for PostgreSQL, set by docker-compose.yml
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	// Hashing and encryption for emails, keys from docker/.env
	emails, err := secure.NewEmailProtector(os.Getenv("EMAIL_ENC_KEY"), os.Getenv("EMAIL_HASH_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	// Create Postgres driver with connection string and get db (type *gorm.DB)
	// TranslateError: true converts duplicate emails to gorm.ErrDuplicatedKey
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		log.Fatal(err)
	}

	// Create or update the tables to match the models
	if err := db.AutoMigrate(&models.User{}); err != nil {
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

	// Sign up: create a new user
	api.POST("/auth/register", func(c *gin.Context) {
		var req registerRequest
		// Read the JSON body into req and check the binding rules
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
			return
		}
		// bcrypt only uses the first 72 bytes of a password
		if len(req.Password) > 72 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "password is too long"})
			return
		}

		// Salted password hash (the salt is stored inside the hash)
		passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}

		// Encrypted email for reading it back later
		encryptedEmail, err := emails.Encrypt(req.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}

		user := models.User{
			EmailHash:      emails.Hash(req.Email),
			EmailEncrypted: encryptedEmail,
			PasswordHash:   string(passwordHash),
			DisplayName:    req.DisplayName,
		}

		// INSERT into users; the unique index rejects a second account with the same email
		if err := db.Create(&user).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				c.JSON(http.StatusConflict, gin.H{"error": "email is already registered"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}

		c.JSON(http.StatusCreated, user)
	})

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
