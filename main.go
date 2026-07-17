package main

import (
	"database/sql"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"ticket-system/handlers"
	"ticket-system/middleware"
	"ticket-system/repository"
)

func main() {
	// Initialize Structured Logging
	var logHandler slog.Handler
	logFormat := strings.ToLower(os.Getenv("LOG_FORMAT"))
	if logFormat == "json" {
		logHandler = slog.NewJSONHandler(os.Stdout, nil)
	} else {
		logHandler = slog.NewTextHandler(os.Stdout, nil)
	}
	logger := slog.New(logHandler)
	slog.SetDefault(logger)

	// Determine Database Type
	dbType := strings.ToLower(os.Getenv("DB_TYPE"))
	if dbType == "" {
		dbType = "memory" // default
	}

	var userRepo repository.UserRepository
	var ticketRepo repository.TicketRepository
	var sqlDB *sql.DB

	if dbType == "sqlite" {
		dbPath := os.Getenv("DB_PATH")
		if dbPath == "" {
			dbPath = "tickets.db" // default
		}
		logger.Info("Initializing SQLite connection", slog.String("path", dbPath))

		var err error
		sqlDB, err = sql.Open("sqlite", dbPath)
		if err != nil {
			logger.Error("Failed to open SQLite database", slog.Any("error", err))
			os.Exit(1)
		}
		defer sqlDB.Close()

		// Verify connection
		if err := sqlDB.Ping(); err != nil {
			logger.Error("Failed to ping SQLite database", slog.Any("error", err))
			os.Exit(1)
		}

		// Initialize Schema
		if err := repository.InitSQLiteSchema(sqlDB); err != nil {
			logger.Error("Failed to run SQLite schema migrations", slog.Any("error", err))
			os.Exit(1)
		}

		userRepo = repository.NewSQLiteUserRepository(sqlDB)
		ticketRepo = repository.NewSQLiteTicketRepository(sqlDB)
		logger.Info("Database initialized successfully with SQLite")
	} else {
		logger.Info("Database initialized successfully with in-memory storage")
		userRepo = repository.NewInMemoryUserRepository()
		ticketRepo = repository.NewInMemoryTicketRepository()
	}

	// Initialize Handlers with Component-specific Loggers
	rootHandler := handlers.NewRootHandler()
	healthHandler := handlers.NewHealthHandler()
	authHandler := handlers.NewAuthHandler(userRepo, logger.With("component", "auth"))
	ticketHandler := handlers.NewTicketHandler(ticketRepo, logger.With("component", "tickets"))

	// Create ServeMux router
	mux := http.NewServeMux()

	// Public routes
	mux.Handle("GET /", rootHandler)
	mux.Handle("GET /health", healthHandler)
	mux.HandleFunc("POST /auth/register", authHandler.Register)
	mux.HandleFunc("POST /auth/login", authHandler.Login)

	// Protected routes (require AuthMiddleware)
	mux.Handle("POST /tickets", middleware.AuthMiddleware(http.HandlerFunc(ticketHandler.Create)))
	mux.Handle("GET /tickets", middleware.AuthMiddleware(http.HandlerFunc(ticketHandler.List)))
	mux.Handle("GET /tickets/{id}", middleware.AuthMiddleware(http.HandlerFunc(ticketHandler.GetByID)))
	mux.Handle("PATCH /tickets/{id}/status", middleware.AuthMiddleware(http.HandlerFunc(ticketHandler.UpdateStatus)))

	// Get port from environment
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	logger.Info("Server starting...", slog.String("port", port), slog.String("db_type", dbType))
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
