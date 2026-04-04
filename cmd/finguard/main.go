package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/1107-adishjain/finguard/app"
	cfg "github.com/1107-adishjain/finguard/pkg/config"
	"github.com/1107-adishjain/finguard/pkg/database"
	"github.com/1107-adishjain/finguard/pkg/models"
	"github.com/1107-adishjain/finguard/pkg/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	config, err := cfg.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config variables: %v", err)
	}
	log.Println("✓ Config variables loaded successfully")

	// Set Gin mode
	gin.SetMode(config.GinMode)

	// Connect to database
	db, err := database.NewPostgres(config)
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	log.Println("✓ Connected to database successfully")

	// Auto-migrate models
	err = db.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatalf("Error migrating user model: %v", err)
	}
	log.Println("✓ User model migration completed successfully")

	err = db.AutoMigrate(&models.FinancialRecord{})
	if err != nil {
		log.Fatalf("Error migrating financial record model: %v", err)
	}
	log.Println("✓ Financial record model migration completed successfully")

	// Initialize application
	application := app.New(config, db)

	// Setup router
	router := routes.SetupRouter(application)

	port:= config.PORT
	if port == "" {
		port = "8080"
	}
	// Create HTTP server
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		IdleTimeout:  60 * time.Minute,
		ReadTimeout:  10 * time.Minute,
		WriteTimeout: 10 * time.Minute,
	}

	// Channel to receive shutdown errors
	shutdownErrors := make(chan error)

	// Graceful shutdown handler
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
		s := <-quit
		log.Printf("Received shutdown signal: %v", s)

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		shutdownErrors <- srv.Shutdown(ctx)
	}()

	// Start server
	log.Printf("✓ Starting FinGuard API on port %s", port)
	err = srv.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		log.Fatalf("Error starting server: %v", err)
	}

	// Wait for shutdown to complete
	shutdownErr := <-shutdownErrors
	if shutdownErr != nil {
		log.Fatalf("Error during server shutdown: %v", shutdownErr)
	}
	log.Println("✓ Server shutdown gracefully")
}
