package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/bArtG/internal/middleware"
	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/services"
	"github.com/bArtG/internal/utils"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ResidentHandler struct {
	resident *services.ResidentService
}

func NewResidentHandler(resident *services.ResidentService) *ResidentHandler {
	return &ResidentHandler{resident: resident}
}

type createResidentRequest struct {
	FullName         string   `json:"fullName" binding:"required"`
	DateOfBirth      string   `json:"dateOfBirth" binding:"required"`
	RoomNumber       string   `json:"roomNumber" binding:"required"`
	EmergencyContact string   `json:"emergencyContact"`
	MedicalNotes     string   `json:"medicalNotes"`
	AssignedStaffIDs []string `json:"assignedStaffIds"`
}

func (h *ResidentHandler) Create(c *gin.Context) {
	var req createResidentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	dob, err := time.Parse("2006-01-02", req.DateOfBirth)
	if err != nil {
		utils.BadRequest(c, "Invalid date of birth format (use YYYY-MM-DD)")
		return
	}

	facilityID, _ := middleware.GetFacilityID(c)
	actorID, _ := middleware.GetUserID(c)

	var staffIDs []primitive.ObjectID
	for _, sid := range req.AssignedStaffIDs {
		id, err := parseObjectID(sid)
		if err == nil {
			staffIDs = append(staffIDs, id)
		}
	}

	resident := &models.Resident{
		FacilityID:       facilityID,
		FullName:         req.FullName,
		DateOfBirth:      dob,
		RoomNumber:       req.RoomNumber,
		EmergencyContact: req.EmergencyContact,
		MedicalNotes:     req.MedicalNotes,
		AssignedStaffIDs: staffIDs,
	}

	if err := h.resident.Create(c.Request.Context(), resident, actorID); err != nil {
		utils.InternalError(c, "Failed to create resident")
		return
	}
	utils.Success(c, http.StatusCreated, "Resident created", resident)
}

func (h *ResidentHandler) List(c *gin.Context) {
	facilityID, _ := middleware.GetFacilityID(c)
	userID, _ := middleware.GetUserID(c)
	role := middleware.GetRole(c)

	linked := middleware.GetLinkedResidents(c)
	residents, err := h.resident.List(c.Request.Context(), facilityID, role, userID, linked)
	if err != nil {
		utils.Forbidden(c, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, "Residents retrieved", residents)
}

func (h *ResidentHandler) Get(c *gin.Context) {
	id, err := parseObjectID(c.Param("id"))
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

	resident, err := h.resident.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.NotFound(c, "Resident not found")
		return
	}
	utils.Success(c, http.StatusOK, "Resident retrieved", resident)
}

func (h *ResidentHandler) Snapshot(c *gin.Context) {
	id, err := parseObjectID(c.Param("id"))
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

	snapshot, err := h.resident.GetSnapshot(c.Request.Context(), id)
	if err != nil {
		utils.NotFound(c, "Resident not found")
		return
	}
	utils.Success(c, http.StatusOK, "Resident snapshot retrieved", snapshot)
}

type updateResidentRequest struct {
	FullName    string `json:"fullName"`
	RoomNumber  string `json:"roomNumber"`
	Version     int    `json:"version" binding:"required"`
}

func (h *ResidentHandler) Update(c *gin.Context) {
	id, err := parseObjectID(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "Invalid resident ID")
		return
	}

	var req updateResidentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	actorID, _ := middleware.GetUserID(c)
	resident, err := h.resident.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.NotFound(c, "Resident not found")
		return
	}

	if req.FullName != "" {
		resident.FullName = req.FullName
	}
	if req.RoomNumber != "" {
		resident.RoomNumber = req.RoomNumber
	}

	if err := h.resident.Update(c.Request.Context(), resident, req.Version, actorID); err != nil {
		if errors.Is(err, services.ErrVersionConflict) {
			utils.Error(c, http.StatusConflict, err.Error())
			return
		}
		utils.InternalError(c, "Failed to update resident")
		return
	}
	utils.Success(c, http.StatusOK, "Resident updated", resident)
}
