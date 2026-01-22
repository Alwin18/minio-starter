package routes

import (
	"github.com/Alwin18/minio-starter/internal/handlers"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/healthcheck"
	"github.com/gofiber/fiber/v2/middleware/monitor"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

type RouteConfig struct {
	App         *fiber.App
	FileHandler *handlers.FileHandler
}

func (c *RouteConfig) Setup() {
	v1 := c.App.Group("/api/v1")

	c.App.Use(recover.New())
	c.App.Use(healthcheck.New())

	// monitor
	v1.Get("/monitor", monitor.New())

	v1.Post("/upload", c.FileHandler.UploadFile)
	v1.Get("/file/:bucket/:name", c.FileHandler.GetFile)
}
