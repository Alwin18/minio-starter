package handlers

import (
	"github.com/Alwin18/minio-starter/internal/services"
	"github.com/gofiber/fiber/v2"
)

type FileHandler struct {
	service *services.FileService
}

func NewFileHandler(service *services.FileService) *FileHandler {
	return &FileHandler{
		service: service,
	}
}

func (h *FileHandler) UploadFile(ctx *fiber.Ctx) error {
	url, err := h.service.UploadFile(ctx)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "upload successful",
		"url":     url,
	})
}

func (h *FileHandler) GetFile(ctx *fiber.Ctx) error {
	return h.service.GetFile(ctx)
}
