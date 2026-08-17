package httptransport

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/cry050/community-kitchen/internal/platform/storage"
	"github.com/gin-gonic/gin"
)

type AttachmentHandler struct {
	files *storage.LocalFileStorage
}

type uploadResponse struct {
	Path     string `json:"path"`
	Filename string `json:"filename"`
	MimeType string `json:"mime_type"`
	Size     int    `json:"size"`
}

// Upload accepts multipart file uploads and stores them via the offline
// file storage adapter. Validates size and MIME type.
func (h *AttachmentHandler) Upload(c *gin.Context) {
	if h.files == nil {
		respondDomainError(c, storage.ErrNoStorage)
		return
	}
	file, err := c.FormFile("file")
	if err != nil {
		respondValidationError(c, err)
		return
	}
	if file.Size > h.files.MaxBytes {
		respondDomainError(c, storage.ErrTooLarge)
		return
	}
	mt := file.Header.Get("Content-Type")
	if mt == "" {
		mt = "application/octet-stream"
	}
	if _, ok := h.files.AllowedTypes[strings.ToLower(strings.TrimSpace(mt))]; !ok {
		respondDomainError(c, storage.ErrNotAllowed)
		return
	}
	src, err := file.Open()
	if err != nil {
		respondDomainError(c, err)
		return
	}
	defer src.Close()
	data, err := io.ReadAll(src)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	path, err := h.files.Save(c.Request.Context(), filepath.Base(file.Filename), mt, data)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, uploadResponse{
		Path:     path,
		Filename: filepath.Base(file.Filename),
		MimeType: mt,
		Size:     len(data),
	})
}

// Download serves a previously stored attachment.
func (h *AttachmentHandler) Download(c *gin.Context) {
	if h.files == nil {
		respondDomainError(c, storage.ErrNoStorage)
		return
	}
	full := c.Param("path")
	if full == "" {
		full = strings.TrimPrefix(c.Request.URL.Path, "/api/v1/attachments/")
	}
	full = strings.TrimPrefix(full, "/")
	if full == "" {
		c.Status(http.StatusNotFound)
		return
	}
	data, err := h.files.Read(c.Request.Context(), full)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	ext := strings.ToLower(filepath.Ext(full))
	ct := "application/octet-stream"
	switch ext {
	case ".jpg", ".jpeg":
		ct = "image/jpeg"
	case ".png":
		ct = "image/png"
	case ".webp":
		ct = "image/webp"
	case ".pdf":
		ct = "application/pdf"
	}
	c.Header("Content-Type", ct)
	c.Header("Content-Disposition", "attachment; filename=\""+filepath.Base(full)+"\"")
	c.Data(http.StatusOK, ct, data)
}
