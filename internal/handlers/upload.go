package handlers

import (
	"net/http"

	"github.com/bArtG/internal/services"
	"github.com/bArtG/internal/utils"
	"github.com/gin-gonic/gin"
)

type UploadHandler struct {
	storage *services.StorageService
}

func NewUploadHandler(storage *services.StorageService) *UploadHandler {
	return &UploadHandler{storage: storage}
}

func (h *UploadHandler) Upload(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		utils.BadRequest(c, "File is required")
		return
	}
	defer file.Close()

	folder := c.DefaultPostForm("folder", "uploads")
	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	url, err := h.storage.Upload(c.Request.Context(), folder, header.Filename, file, contentType)
	if err != nil {
		utils.InternalError(c, "File upload failed")
		return
	}

	utils.Success(c, http.StatusOK, "File uploaded", gin.H{"url": url})
}
