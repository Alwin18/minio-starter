package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Alwin18/minio-starter/config"
	"github.com/gofiber/fiber/v2"
	log "github.com/sirupsen/logrus"

	"github.com/joho/godotenv"
)

func main() {
	// cancellation signal to goroutines using the given context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	defer func() {
		if r := recover(); r != nil {
			log.Printf("Application panicked: %v", r)
		}
	}()

	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Warnf("Error loading .env file")
	}

	// Load config
	cfg, err := config.LoadEnv()
	if err != nil {
		panic(err)
	}

	log := config.NewLogger(cfg)
	app := config.NewFiber(cfg)
	minio := config.NewMinioClient(cfg)

	// application bootstrap
	config.Bootstrap(&config.BootstrapConfig{
		App:   app,
		Log:   log,
		Cfg:   cfg,
		Minio: minio,
	})

	serverErrors := make(chan error, 1)
	go startServer(app, ":"+cfg.ServerPort, serverErrors)
	handleGracefulShutdown(ctx, app, serverErrors)
}

func startServer(app *fiber.App, address string, errs chan<- error) {
	if err := app.Listen(address); err != nil {
		errs <- fmt.Errorf("error starting server: %w", err)
	}
	log.Info("Server started")
}

func handleGracefulShutdown(ctx context.Context, app *fiber.App, serverErrors <-chan error) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		log.Fatalf("Server error: %v", err)
	case <-quit:
		log.Info("Shutting down server...")
		if err := app.Shutdown(); err != nil {
			log.Fatalf("Error during server shutdown: %v", err)
		}
	case <-ctx.Done():
		log.Info("Server exiting due to context cancellation")
	}

	log.Info("Server exited")
}
