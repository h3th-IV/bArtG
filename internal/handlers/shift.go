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
)

type ShiftHandler struct {
	shift *services.ShiftService
}

func NewShiftHandler(shift *services.ShiftService) *ShiftHandler {
	return &ShiftHandler{shift: shift}
}

type createShiftRequest struct {
	UserID         string `json:"userId" binding:"required"`
	ScheduledStart string `json:"scheduledStart" binding:"required"`
	ScheduledEnd   string `json:"scheduledEnd" binding:"required"`
}

func (h *ShiftHandler) Create(c *gin.Context) {
	var req createShiftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	userID, err := parseObjectID(req.UserID)
	if err != nil {
		utils.BadRequest(c, "Invalid user ID")
		return
	}

	start, err := time.Parse(time.RFC3339, req.ScheduledStart)
	if err != nil {
		utils.BadRequest(c, "Invalid scheduledStart format")
		return
	}
	end, err := time.Parse(time.RFC3339, req.ScheduledEnd)
	if err != nil {
		utils.BadRequest(c, "Invalid scheduledEnd format")
		return
	}

	facilityID, _ := middleware.GetFacilityID(c)
	actorID, _ := middleware.GetUserID(c)

	shift := &models.Shift{
		FacilityID:     facilityID,
		UserID:         userID,
		ScheduledStart: start,
		ScheduledEnd:   end,
	}

	if err := h.shift.Create(c.Request.Context(), shift, actorID); err != nil {
		utils.InternalError(c, "Failed to create shift")
		return
	}
	utils.Success(c, http.StatusCreated, "Shift created", shift)
}

func (h *ShiftHandler) List(c *gin.Context) {
	facilityID, _ := middleware.GetFacilityID(c)
	userID, _ := middleware.GetUserID(c)
	role := middleware.GetRole(c)

	shifts, err := h.shift.List(c.Request.Context(), facilityID, userID, role)
	if err != nil {
		utils.InternalError(c, "Failed to list shifts")
		return
	}
	utils.Success(c, http.StatusOK, "Shifts retrieved", shifts)
}

type clockRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (h *ShiftHandler) ClockIn(c *gin.Context) {
	shiftID, err := parseObjectID(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "Invalid shift ID")
		return
	}

	var req clockRequest
	_ = c.ShouldBindJSON(&req)

	userID, _ := middleware.GetUserID(c)
	location := &models.GeoLocation{Latitude: req.Latitude, Longitude: req.Longitude}

	shift, err := h.shift.ClockIn(c.Request.Context(), shiftID, userID, location)
	if err != nil {
		if errors.Is(err, services.ErrShiftNotOwned) || errors.Is(err, services.ErrAlreadyClockedIn) {
			utils.BadRequest(c, err.Error())
			return
		}
		utils.InternalError(c, "Clock in failed")
		return
	}
	utils.Success(c, http.StatusOK, "Clocked in successfully", shift)
}

func (h *ShiftHandler) ClockOut(c *gin.Context) {
	shiftID, err := parseObjectID(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "Invalid shift ID")
		return
	}

	var req clockRequest
	_ = c.ShouldBindJSON(&req)

	userID, _ := middleware.GetUserID(c)
	location := &models.GeoLocation{Latitude: req.Latitude, Longitude: req.Longitude}

	shift, err := h.shift.ClockOut(c.Request.Context(), shiftID, userID, location)
	if err != nil {
		if errors.Is(err, services.ErrShiftNotOwned) || errors.Is(err, services.ErrNotClockedIn) {
			utils.BadRequest(c, err.Error())
			return
		}
		utils.InternalError(c, "Clock out failed")
		return
	}
	utils.Success(c, http.StatusOK, "Clocked out successfully", shift)
}
