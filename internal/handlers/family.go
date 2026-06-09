package handlers

import (
	"net/http"

	"github.com/bArtG/internal/middleware"
	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/services"
	"github.com/bArtG/internal/utils"
	"github.com/gin-gonic/gin"
)

type FamilyHandler struct {
	family   *services.FamilyService
	resident *services.ResidentService
}

func NewFamilyHandler(family *services.FamilyService, resident *services.ResidentService) *FamilyHandler {
	return &FamilyHandler{family: family, resident: resident}
}

type sendMessageRequest struct {
	ResidentID  string `json:"residentId" binding:"required"`
	RecipientID string `json:"recipientId" binding:"required"`
	Content     string `json:"content" binding:"required"`
}

func (h *FamilyHandler) SendMessage(c *gin.Context) {
	var req sendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	residentID, err := parseObjectID(req.ResidentID)
	if err != nil {
		utils.BadRequest(c, "Invalid resident ID")
		return
	}
	recipientID, err := parseObjectID(req.RecipientID)
	if err != nil {
		utils.BadRequest(c, "Invalid recipient ID")
		return
	}

	userID, _ := middleware.GetUserID(c)
	role := middleware.GetRole(c)
	linked := middleware.GetLinkedResidents(c)
	if err := h.resident.CanAccess(c.Request.Context(), role, userID, residentID, linked); err != nil {
		utils.Forbidden(c, err.Error())
		return
	}

	facilityID, _ := middleware.GetFacilityID(c)
	msg := &models.FamilyMessage{
		FacilityID:  facilityID,
		ResidentID:  residentID,
		SenderID:    userID,
		RecipientID: recipientID,
		Content:     req.Content,
	}

	if err := h.family.SendMessage(c.Request.Context(), msg); err != nil {
		utils.InternalError(c, "Failed to send message")
		return
	}
	utils.Success(c, http.StatusCreated, "Message sent", msg)
}

func (h *FamilyHandler) ListMessages(c *gin.Context) {
	residentID, err := parseObjectID(c.Param("residentId"))
	if err != nil {
		utils.BadRequest(c, "Invalid resident ID")
		return
	}

	userID, _ := middleware.GetUserID(c)
	role := middleware.GetRole(c)
	linked := middleware.GetLinkedResidents(c)
	if err := h.resident.CanAccess(c.Request.Context(), role, userID, residentID, linked); err != nil {
		utils.Forbidden(c, err.Error())
		return
	}

	messages, err := h.family.ListMessages(c.Request.Context(), residentID)
	if err != nil {
		utils.InternalError(c, "Failed to list messages")
		return
	}
	utils.Success(c, http.StatusOK, "Messages retrieved", messages)
}

func (h *FamilyHandler) MarkMessageRead(c *gin.Context) {
	id, err := parseObjectID(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "Invalid message ID")
		return
	}

	if err := h.family.MarkMessageRead(c.Request.Context(), id); err != nil {
		utils.InternalError(c, "Failed to mark message as read")
		return
	}
	utils.Success(c, http.StatusOK, "Message marked as read", nil)
}

func (h *FamilyHandler) ListMediaFeed(c *gin.Context) {
	residentID, err := parseObjectID(c.Param("residentId"))
	if err != nil {
		utils.BadRequest(c, "Invalid resident ID")
		return
	}

	userID, _ := middleware.GetUserID(c)
	role := middleware.GetRole(c)
	linked := middleware.GetLinkedResidents(c)
	if err := h.resident.CanAccess(c.Request.Context(), role, userID, residentID, linked); err != nil {
		utils.Forbidden(c, err.Error())
		return
	}

	items, err := h.family.ListMediaFeed(c.Request.Context(), residentID)
	if err != nil {
		utils.InternalError(c, "Failed to list media feed")
		return
	}
	utils.Success(c, http.StatusOK, "Media feed retrieved", items)
}

type addMediaRequest struct {
	ResidentID string `json:"residentId" binding:"required"`
	URL        string `json:"url" binding:"required"`
	MediaType  string `json:"mediaType" binding:"required"`
	Caption    string `json:"caption"`
}

func (h *FamilyHandler) AddMedia(c *gin.Context) {
	var req addMediaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	residentID, err := parseObjectID(req.ResidentID)
	if err != nil {
		utils.BadRequest(c, "Invalid resident ID")
		return
	}

	facilityID, _ := middleware.GetFacilityID(c)
	actorID, _ := middleware.GetUserID(c)

	item := &models.MediaFeedItem{
		FacilityID: facilityID,
		ResidentID: residentID,
		URL:        req.URL,
		MediaType:  req.MediaType,
		Caption:    req.Caption,
	}

	if err := h.family.AddMediaItem(c.Request.Context(), item, actorID); err != nil {
		utils.InternalError(c, "Failed to add media item")
		return
	}
	utils.Success(c, http.StatusCreated, "Media item added", item)
}
