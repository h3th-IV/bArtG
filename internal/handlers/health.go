package handlers

import (
	"net/http"

	"github.com/bArtG/internal/utils"
	"github.com/gin-gonic/gin"
)

func Health(c *gin.Context) {
	utils.Success(c, http.StatusOK, "Service is healthy", gin.H{
		"status": "ok",
	})
}
