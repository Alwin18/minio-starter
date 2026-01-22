package config

import (
	"github.com/Alwin18/minio-starter/internal/handlers"
	"github.com/Alwin18/minio-starter/internal/routes"
	"github.com/Alwin18/minio-starter/internal/services"
	"github.com/gofiber/fiber/v2"
	"github.com/minio/minio-go/v7"
	"github.com/sirupsen/logrus"
)

type BootstrapConfig struct {
	App   *fiber.App
	Log   *logrus.Logger
	Cfg   *Config
	Minio *minio.Client
}

func Bootstrap(cfg *BootstrapConfig) {
	fileService := services.NewFileService(cfg.Minio, cfg.Log)
	fileHandler := handlers.NewFileHandler(fileService)

	// route config
	routeConfig := routes.RouteConfig{
		App:         cfg.App,
		FileHandler: fileHandler,
	}

	routeConfig.Setup()
}
