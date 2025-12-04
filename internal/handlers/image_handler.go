package handlers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"

	"github.com/Isc740/gym-image-server/internal/config"
	"github.com/Isc740/gym-image-server/internal/models"
	"github.com/Isc740/gym-image-server/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ImageHandlerInterface interface {
	Upload(c *gin.Context)
	GetMetadata(c *gin.Context)
	Download(c *gin.Context)
	Delete(c *gin.Context)
}

var _ ImageHandlerInterface = (*ImageHandler)(nil)

type ImageHandler struct {
	repo repository.ImageRepository
	log  *zap.SugaredLogger
	v    *validator.Validate
	cfg  *config.Config
}

func NewImageHandler(r repository.ImageRepository, logger *zap.SugaredLogger, cfg *config.Config) *ImageHandler {
	return &ImageHandler{
		repo: r,
		log:  logger,
		v:    validator.New(),
		cfg:  cfg,
	}
}

// POST /api/:category
func (h *ImageHandler) Upload(c *gin.Context) {
	category := c.Param("category") // ejercicios, logos, misc
	if category != "ejercicios" && category != "logos" && category != "misc" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category"})
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		h.log.Errorf("failed to get file: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}
	defer file.Close()

	if header.Size == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file cannot be empty"})
		return
	}

	// Validar que el nombre del archivo no esté vacío
	if header.Filename == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "filename cannot be empty"})
		return
	}

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	meta := &models.ImageMetadata{
		Filename:    header.Filename,
		ContentType: contentType,
		ImageType:   category,
	}

	if err := h.v.Struct(meta); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()

	saved, err := h.repo.Save(ctx, meta, file)
	if err != nil {
		h.log.Errorf("save error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}

	resp := models.ImageResponse{
		ID:        saved.ID.Hex(),
		Filename:  saved.Filename,
		ImageType: saved.ImageType,
		URL:       fmt.Sprintf("%s/api/%s/%s/download", h.cfg.ServerURL, category, saved.ID.Hex()),
		Size:      saved.Size,
		CreatedAt: saved.CreatedAt,
		UpdatedAt: saved.UpdatedAt,
	}

	c.JSON(http.StatusCreated, resp)
}

// Get metadata: GET /api/:category/:id
func (h *ImageHandler) GetMetadata(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	meta, err := h.repo.GetMetadata(ctx, id)
	if err != nil {
		if err == repository.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		h.log.Errorf("get metadata error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	resp := models.ImageResponse{
		ID:        meta.ID.Hex(),
		Filename:  meta.Filename,
		ImageType: meta.ImageType,
		URL:       fmt.Sprintf("%s/api/%s/%s/download", h.cfg.ServerURL, meta.ImageType, meta.ID.Hex()),
		Size:      meta.Size,
		CreatedAt: meta.CreatedAt,
		UpdatedAt: meta.UpdatedAt,
	}
	c.JSON(http.StatusOK, resp)
}

// GET /api/:category/:id/download
func (h *ImageHandler) Download(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()
	meta, err := h.repo.GetMetadata(ctx, id)
	if err != nil {
		if err == repository.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		h.log.Errorf("get metadata error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	reader, err := h.repo.Download(ctx, meta)
	if err != nil {
		h.log.Errorf("download error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file"})
		return
	}
	defer reader.Close()

	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", meta.Filename))
	c.Header("Content-Type", meta.ContentType)
	c.Header("Content-Length", fmt.Sprintf("%d", meta.Size))
	// stream
	_, err = io.Copy(c.Writer, reader)
	if err != nil {
		h.log.Errorf("stream error: %v", err)
	}
}

// DELETE /api/:category/:id
func (h *ImageHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	if err := h.repo.Delete(ctx, id); err != nil {
		if err == repository.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		h.log.Errorf("delete error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete"})
		return
	}
	c.Status(http.StatusNoContent)
}
