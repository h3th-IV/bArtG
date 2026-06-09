package handlers

import (
	"net/http"
	"time"

	"github.com/bArtG/internal/middleware"
	"github.com/bArtG/internal/services"
	"github.com/bArtG/internal/utils"
	"github.com/gin-gonic/gin"
)

type SyncHandler struct {
	sync *services.SyncService
}

func NewSyncHandler(sync *services.SyncService) *SyncHandler {
	return &SyncHandler{sync: sync}
}

func (h *SyncHandler) Sync(c *gin.Context) {
	facilityID, _ := middleware.GetFacilityID(c)

	sinceStr := c.Query("since")
	var since time.Time
	if sinceStr != "" {
		var err error
		since, err = time.Parse(time.RFC3339, sinceStr)
		if err != nil {
			utils.BadRequest(c, "Invalid since parameter (use RFC3339)")
			return
		}
	}

	payload, err := h.sync.SyncSince(c.Request.Context(), facilityID, since)
	if err != nil {
		utils.InternalError(c, "Sync failed")
		return
	}
	utils.Success(c, http.StatusOK, "Sync completed", payload)
}
