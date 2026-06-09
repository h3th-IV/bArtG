package handlers

import (
	"net/http"
	"time"

	"github.com/bArtG/internal/middleware"
	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/services"
	"github.com/bArtG/internal/utils"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CareHandler struct {
	care     *services.CareService
	resident *services.ResidentService
}

func NewCareHandler(care *services.CareService, resident *services.ResidentService) *CareHandler {
	return &CareHandler{care: care, resident: resident}
}

type medicationLogRequest struct {
	ResidentID     string `json:"residentId" binding:"required"`
	MedicationName string `json:"medicationName" binding:"required"`
	Dosage         string `json:"dosage" binding:"required"`
	ScheduledAt    string `json:"scheduledAt" binding:"required"`
	Status         string `json:"status" binding:"required"`
	Notes          string `json:"notes"`
	IdempotencyKey string `json:"idempotencyKey"`
}

func (h *CareHandler) checkResidentAccess(c *gin.Context, residentID primitive.ObjectID) bool {
	userID, _ := middleware.GetUserID(c)
	role := middleware.GetRole(c)
	linked := middleware.GetLinkedResidents(c)
	if err := h.resident.CanAccess(c.Request.Context(), role, userID, residentID, linked); err != nil {
		utils.Forbidden(c, err.Error())
		return false
	}
	return true
}

func (h *CareHandler) LogMedication(c *gin.Context) {
	var req medicationLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	residentID, err := parseObjectID(req.ResidentID)
	if err != nil {
		utils.BadRequest(c, "Invalid resident ID")
		return
	}

	if middleware.GetRole(c) == models.RoleFamily {
		utils.Forbidden(c, "Family members cannot log medications")
		return
	}

	scheduledAt, err := time.Parse(time.RFC3339, req.ScheduledAt)
	if err != nil {
		utils.BadRequest(c, "Invalid scheduledAt format")
		return
	}

	facilityID, _ := middleware.GetFacilityID(c)
	actorID, _ := middleware.GetUserID(c)

	if req.IdempotencyKey == "" {
		req.IdempotencyKey = c.GetHeader("X-Idempotency-Key")
	}

	log := &models.MedicationLog{
		FacilityID:     facilityID,
		ResidentID:     residentID,
		MedicationName: req.MedicationName,
		Dosage:         req.Dosage,
		ScheduledAt:    scheduledAt,
		Status:         req.Status,
		Notes:          req.Notes,
		IdempotencyKey: req.IdempotencyKey,
	}

	if err := h.care.LogMedication(c.Request.Context(), log, actorID); err != nil {
		utils.InternalError(c, "Failed to log medication")
		return
	}
	utils.Success(c, http.StatusCreated, "Medication logged", log)
}

func (h *CareHandler) ListMedication(c *gin.Context) {
	residentID, err := parseObjectID(c.Param("residentId"))
	if err != nil {
		utils.BadRequest(c, "Invalid resident ID")
		return
	}
	if !h.checkResidentAccess(c, residentID) {
		return
	}

	limit := parseLimit(c.Query("limit"), 20)
	logs, err := h.care.ListMedication(c.Request.Context(), residentID, limit)
	if err != nil {
		utils.InternalError(c, "Failed to list medication logs")
		return
	}
	utils.Success(c, http.StatusOK, "Medication logs retrieved", logs)
}

type dietaryLogRequest struct {
	ResidentID     string `json:"residentId" binding:"required"`
	MealType       string `json:"mealType" binding:"required"`
	IntakeLevel    string `json:"intakeLevel" binding:"required"`
	Notes          string `json:"notes"`
	IdempotencyKey string `json:"idempotencyKey"`
}

func (h *CareHandler) LogDietary(c *gin.Context) {
	var req dietaryLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	residentID, err := parseObjectID(req.ResidentID)
	if err != nil {
		utils.BadRequest(c, "Invalid resident ID")
		return
	}

	if middleware.GetRole(c) == models.RoleFamily {
		utils.Forbidden(c, "Family members cannot log dietary records")
		return
	}

	facilityID, _ := middleware.GetFacilityID(c)
	actorID, _ := middleware.GetUserID(c)

	if req.IdempotencyKey == "" {
		req.IdempotencyKey = c.GetHeader("X-Idempotency-Key")
	}

	log := &models.DietaryLog{
		FacilityID:     facilityID,
		ResidentID:     residentID,
		MealType:       req.MealType,
		IntakeLevel:    req.IntakeLevel,
		Notes:          req.Notes,
		IdempotencyKey: req.IdempotencyKey,
	}

	if err := h.care.LogDietary(c.Request.Context(), log, actorID); err != nil {
		utils.InternalError(c, "Failed to log dietary record")
		return
	}
	utils.Success(c, http.StatusCreated, "Dietary record logged", log)
}

func (h *CareHandler) ListDietary(c *gin.Context) {
	residentID, err := parseObjectID(c.Param("residentId"))
	if err != nil {
		utils.BadRequest(c, "Invalid resident ID")
		return
	}
	if !h.checkResidentAccess(c, residentID) {
		return
	}

	limit := parseLimit(c.Query("limit"), 20)
	logs, err := h.care.ListDietary(c.Request.Context(), residentID, limit)
	if err != nil {
		utils.InternalError(c, "Failed to list dietary logs")
		return
	}
	utils.Success(c, http.StatusOK, "Dietary logs retrieved", logs)
}

type activityLogRequest struct {
	ResidentID      string `json:"residentId" binding:"required"`
	ActivityType    string `json:"activityType" binding:"required"`
	Description     string `json:"description" binding:"required"`
	DurationMinutes int    `json:"durationMinutes"`
	IdempotencyKey  string `json:"idempotencyKey"`
}

func (h *CareHandler) LogActivity(c *gin.Context) {
	var req activityLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	residentID, err := parseObjectID(req.ResidentID)
	if err != nil {
		utils.BadRequest(c, "Invalid resident ID")
		return
	}

	if middleware.GetRole(c) == models.RoleFamily {
		utils.Forbidden(c, "Family members cannot log activities")
		return
	}

	facilityID, _ := middleware.GetFacilityID(c)
	actorID, _ := middleware.GetUserID(c)

	if req.IdempotencyKey == "" {
		req.IdempotencyKey = c.GetHeader("X-Idempotency-Key")
	}

	log := &models.ActivityLog{
		FacilityID:      facilityID,
		ResidentID:      residentID,
		ActivityType:    req.ActivityType,
		Description:     req.Description,
		DurationMinutes: req.DurationMinutes,
		IdempotencyKey:  req.IdempotencyKey,
	}

	if err := h.care.LogActivity(c.Request.Context(), log, actorID); err != nil {
		utils.InternalError(c, "Failed to log activity")
		return
	}
	utils.Success(c, http.StatusCreated, "Activity logged", log)
}

func (h *CareHandler) ListActivity(c *gin.Context) {
	residentID, err := parseObjectID(c.Param("residentId"))
	if err != nil {
		utils.BadRequest(c, "Invalid resident ID")
		return
	}
	if !h.checkResidentAccess(c, residentID) {
		return
	}

	limit := parseLimit(c.Query("limit"), 20)
	logs, err := h.care.ListActivity(c.Request.Context(), residentID, limit)
	if err != nil {
		utils.InternalError(c, "Failed to list activity logs")
		return
	}
	utils.Success(c, http.StatusOK, "Activity logs retrieved", logs)
}
