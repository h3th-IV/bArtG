package handlers

import (
	"net/http"
	"strconv"

	"github.com/bArtG/internal/middleware"
	"github.com/bArtG/internal/services"
	"github.com/bArtG/internal/utils"
	"github.com/gin-gonic/gin"
)

type NotificationHandler struct {
	notif *services.NotificationService
}

func NewNotificationHandler(notif *services.NotificationService) *NotificationHandler {
	return &NotificationHandler{notif: notif}
}

func (h *NotificationHandler) List(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	unreadOnly, _ := strconv.ParseBool(c.DefaultQuery("unreadOnly", "false"))

	notifications, err := h.notif.List(c.Request.Context(), userID, unreadOnly)
	if err != nil {
		utils.InternalError(c, "Failed to list notifications")
		return
	}
	utils.Success(c, http.StatusOK, "Notifications retrieved", notifications)
}

func (h *NotificationHandler) MarkRead(c *gin.Context) {
	id, err := parseObjectID(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "Invalid notification ID")
		return
	}

	userID, _ := middleware.GetUserID(c)
	if err := h.notif.MarkRead(c.Request.Context(), id, userID); err != nil {
		utils.InternalError(c, "Failed to mark notification as read")
		return
	}
	utils.Success(c, http.StatusOK, "Notification marked as read", nil)
}

func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	if err := h.notif.MarkAllRead(c.Request.Context(), userID); err != nil {
		utils.InternalError(c, "Failed to mark notifications as read")
		return
	}
	utils.Success(c, http.StatusOK, "All notifications marked as read", nil)
}
