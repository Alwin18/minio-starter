package services

import (
	"context"
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/minio/minio-go/v7"
	"github.com/sirupsen/logrus"
)

type FileService struct {
	bucket *minio.Client
	log    *logrus.Logger
}

func NewFileService(bucket *minio.Client, log *logrus.Logger) *FileService {
	return &FileService{
		bucket: bucket,
		log:    log,
	}
}

func (s *FileService) UploadFile(ctx *fiber.Ctx) (string, error) {

	file, err := ctx.FormFile("file")
	if err != nil {
		s.log.Error(err)
		return "", fiber.NewError(fiber.StatusBadRequest, "file is required")
	}

	bucketName := ctx.FormValue("bucket_name")
	if bucketName == "" {
		return "", fiber.NewError(fiber.StatusBadRequest, "bucket_name is required")
	}

	src, err := file.Open()
	if err != nil {
		s.log.Error(err)
		return "", fiber.NewError(fiber.StatusInternalServerError, "cannot open file")
	}
	defer src.Close()

	info, err := s.bucket.PutObject(
		context.Background(),
		bucketName,
		file.Filename,
		src,
		file.Size,
		minio.PutObjectOptions{
			ContentType: file.Header.Get("Content-Type"),
		},
	)
	if err != nil {
		s.log.Error(err)
		return "", fiber.NewError(fiber.StatusInternalServerError, "upload failed")
	}

	return fmt.Sprintf("%s/%s", bucketName, info.Key), nil
}

func (s *FileService) GetFile(ctx *fiber.Ctx) error {
	bucketName := ctx.Params("bucket")
	objectName := ctx.Params("name")

	if bucketName == "" || objectName == "" {
		return fiber.NewError(
			fiber.StatusBadRequest,
			"bucket and name are required",
		)
	}

	object, err := s.bucket.GetObject(
		context.Background(),
		bucketName,
		objectName,
		minio.GetObjectOptions{},
	)
	if err != nil {
		s.log.Error(err)
		return fiber.ErrNotFound
	}

	stat, err := object.Stat()
	if err != nil {
		s.log.Error(err)
		return fiber.ErrNotFound
	}

	ctx.Set("Content-Type", stat.ContentType)
	ctx.Set("Content-Length", strconv.FormatInt(stat.Size, 10))
	ctx.Set("Content-Disposition", "inline; filename=\""+objectName+"\"")

	return ctx.SendStream(object)
}
