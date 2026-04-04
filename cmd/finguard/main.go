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
	config, err := cfg.LoadConfig()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	log.Println("config loaded")

	gin.SetMode(config.GinMode)

	db, err := database.NewPostgres(config)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	log.Println("database connected")

	err = db.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatalf("migrate user model: %v", err)
	}
	log.Println("user model migrated")

	err = db.AutoMigrate(&models.FinancialRecord{})
	if err != nil {
		log.Fatalf("migrate financial record model: %v", err)
	}
	log.Println("financial record model migrated")

	application := app.New(config, db)

	router := routes.SetupRouter(application)

	port := config.PORT
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		IdleTimeout:  60 * time.Minute,
		ReadTimeout:  10 * time.Minute,
		WriteTimeout: 10 * time.Minute,
	}

	shutdownErrors := make(chan error)

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
		s := <-quit
		log.Printf("shutdown signal: %v", s)

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		shutdownErrors <- srv.Shutdown(ctx)
	}()

	log.Printf("starting server on :%s", port)
	err = srv.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		log.Fatalf("start server: %v", err)
	}

	shutdownErr := <-shutdownErrors
	if shutdownErr != nil {
		log.Fatalf("shutdown server: %v", shutdownErr)
	}
	log.Println("server stopped")
}
