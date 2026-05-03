package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"employee-mgmt/internal/handlers"
	"employee-mgmt/internal/middleware"
	"employee-mgmt/internal/repositories"
	"employee-mgmt/internal/services"

	_ "github.com/lib/pq"
)

func main() {
	// Database connection string
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}
	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		dbUser = "user"
	}
	dbPass := os.Getenv("DB_PASSWORD")
	if dbPass == "" {
		dbPass = "password"
	}
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "employee_mgmt"
	}
	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPass, dbName)

	var db *sql.DB
	var err error

	// Retry logic for DB connection (useful for docker-compose)
	for i := 0; i < 5; i++ {
		db, err = sql.Open("postgres", connStr)
		if err == nil {
			err = db.Ping()
			if err == nil {
				break
			}
		}
		log.Printf("Failed to connect to DB, retrying in 5s... (%d/5)", i+1)
		time.Sleep(5 * time.Second)
	}

	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("Connected to PostgreSQL successfully.")

	// Initialize Repository (SQL)
	repo := repositories.NewSQLRepository(db)

	// Initialize Services
	empService := services.NewEmployeeService(repo, repo)
	deptService := services.NewDepartmentService(repo)

	// Initialize Handlers
	empHandler := handlers.NewEmployeeHandler(empService)
	deptHandler := handlers.NewDepartmentHandler(deptService)

	// Register Routes
	mux := http.NewServeMux()
	mux.Handle("/employees", empHandler)
	mux.Handle("/employees/", empHandler)
	mux.Handle("/departments", deptHandler)
	mux.Handle("/departments/", deptHandler)
	mux.Handle("/export", empHandler)

	// Middleware chain
	handler := middleware.RecoverMiddleware(mux)
	handler = middleware.LoggingMiddleware(handler)
	handler = middleware.BasicAuthMiddleware(handler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s...", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
