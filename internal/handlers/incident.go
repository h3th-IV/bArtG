package handlers

import (
	"net/http"

	"github.com/bArtG/internal/middleware"
	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/services"
	"github.com/bArtG/internal/utils"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type IncidentHandler struct {
	incident *services.IncidentService
	resident *services.ResidentService
}

func NewIncidentHandler(incident *services.IncidentService, resident *services.ResidentService) *IncidentHandler {
	return &IncidentHandler{incident: incident, resident: resident}
}

type createIncidentRequest struct {
	ResidentID  string              `json:"residentId" binding:"required"`
	Type        string              `json:"type" binding:"required"`
	Description string              `json:"description" binding:"required"`
	Severity    string              `json:"severity" binding:"required"`
	Attachments []models.Attachment `json:"attachments"`
}

func (h *IncidentHandler) Create(c *gin.Context) {
	var req createIncidentRequest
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

	incident := &models.Incident{
		FacilityID:  facilityID,
		ResidentID:  residentID,
		Type:        req.Type,
		Description: req.Description,
		Severity:    req.Severity,
		Attachments: req.Attachments,
	}

	if err := h.incident.Create(c.Request.Context(), incident, actorID); err != nil {
		utils.InternalError(c, "Failed to create incident")
		return
	}
	utils.Success(c, http.StatusCreated, "Incident reported", incident)
}

func (h *IncidentHandler) List(c *gin.Context) {
	facilityID, _ := middleware.GetFacilityID(c)

	var residentID *primitive.ObjectID
	if rid := c.Query("residentId"); rid != "" {
		id, err := parseObjectID(rid)
		if err != nil {
			utils.BadRequest(c, "Invalid resident ID")
			return
		}

		userID, _ := middleware.GetUserID(c)
		role := middleware.GetRole(c)
		linked := middleware.GetLinkedResidents(c)
		if err := h.resident.CanAccess(c.Request.Context(), role, userID, id, linked); err != nil {
			utils.Forbidden(c, err.Error())
			return
		}
		residentID = &id
	}

	incidents, err := h.incident.List(c.Request.Context(), facilityID, residentID)
	if err != nil {
		utils.InternalError(c, "Failed to list incidents")
		return
	}
	utils.Success(c, http.StatusOK, "Incidents retrieved", incidents)
}

type updateIncidentStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func (h *IncidentHandler) UpdateStatus(c *gin.Context) {
	id, err := parseObjectID(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "Invalid incident ID")
		return
	}

	var req updateIncidentStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	actorID, _ := middleware.GetUserID(c)
	facilityID, _ := middleware.GetFacilityID(c)

	incident, err := h.incident.UpdateStatus(c.Request.Context(), id, req.Status, actorID, facilityID)
	if err != nil {
		utils.InternalError(c, "Failed to update incident")
		return
	}
	utils.Success(c, http.StatusOK, "Incident updated", incident)
}
