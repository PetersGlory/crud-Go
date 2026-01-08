package main

import (
	"crud-go/middleware"
	"crud-go/handlers"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"


	// Swagger imports
	httpSwagger "github.com/swaggo/http-swagger"
	_ "crud-go/docs" // This will be generated
)

// @title User Management API
// @version 1.0
// @description This is a user management API with authentication
// @termsOfService http://swagger.io/terms/

// @contact.name Peter Techta
// @contact.email peterglo2200@gmail.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.


type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

var db *sql.DB
var jwtKey = []byte(os.Getenv("JWT_SECRET"))

func main() {
	var err error
	
	// Database connection
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)
	
	// Retry connection
	for i := 0; i < 30; i++ {
		db, err = sql.Open("postgres", connStr)
		if err == nil {
			err = db.Ping()
			if err == nil {
				break
			}
		}
		log.Printf("Waiting for database... attempt %d/30", i+1)
		time.Sleep(2 * time.Second)
	}
	
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()
	
	log.Println("Connected to database successfully")
	
	// Create tables
	createTables()
	
	// Setup routes
	r := mux.NewRouter()


	// Swagger documentation
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	handler := &handlers.Handler{
		DB: db,
	}
	
	r.HandleFunc("/api/login", handler.LoginHandler).Methods("POST")
	r.HandleFunc("/api/register", handler.RegisterHandler).Methods("POST")

	r.HandleFunc("/api/users", middleware.AuthMiddleware(handler.ListUsersHandler)).Methods("GET")
	r.HandleFunc("/api/users/{id}", middleware.AuthMiddleware(handler.GetUserHandler)).Methods("GET")
	r.HandleFunc("/api/users/{id}", middleware.AuthMiddleware(handler.UpdateUserHandler)).Methods("PUT")
	r.HandleFunc("/api/users/{id}", middleware.AuthMiddleware(handler.DeleteUserHandler)).Methods("DELETE")
	// @Summary Health check
	// @Description Check if the API is running
	// @Tags health
	// @Produce json
	// @Success 200 {object} map[string]string
	// @Router /health [get]
	// Health check
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}).Methods("GET")
	
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func createTables() {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		username VARCHAR(50) UNIQUE NOT NULL,
		email VARCHAR(100) UNIQUE NOT NULL,
		password VARCHAR(255) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`
	
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal("Failed to create tables:", err)
	}
	log.Println("Tables created successfully")
}
