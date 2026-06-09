package handlers

import (
	"net/http"
	"time"

	"github.com/bArtG/internal/middleware"
	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/services"
	"github.com/bArtG/internal/utils"
	"github.com/gin-gonic/gin"
)

type BillingHandler struct {
	billing  *services.BillingService
	resident *services.ResidentService
}

func NewBillingHandler(billing *services.BillingService, resident *services.ResidentService) *BillingHandler {
	return &BillingHandler{billing: billing, resident: resident}
}

type createBillingRequest struct {
	ResidentID  string  `json:"residentId" binding:"required"`
	Amount      float64 `json:"amount" binding:"required"`
	PeriodStart string  `json:"periodStart" binding:"required"`
	PeriodEnd   string  `json:"periodEnd" binding:"required"`
	Status      string  `json:"status"`
	DocumentURL string  `json:"documentUrl"`
}

func (h *BillingHandler) Create(c *gin.Context) {
	var req createBillingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	residentID, err := parseObjectID(req.ResidentID)
	if err != nil {
		utils.BadRequest(c, "Invalid resident ID")
		return
	}

	periodStart, err := time.Parse("2006-01-02", req.PeriodStart)
	if err != nil {
		utils.BadRequest(c, "Invalid periodStart format")
		return
	}
	periodEnd, err := time.Parse("2006-01-02", req.PeriodEnd)
	if err != nil {
		utils.BadRequest(c, "Invalid periodEnd format")
		return
	}

	facilityID, _ := middleware.GetFacilityID(c)
	actorID, _ := middleware.GetUserID(c)

	status := req.Status
	if status == "" {
		status = "pending"
	}

	record := &models.BillingRecord{
		FacilityID:  facilityID,
		ResidentID:  residentID,
		Amount:      req.Amount,
		PeriodStart: periodStart,
		PeriodEnd:   periodEnd,
		Status:      status,
		DocumentURL: req.DocumentURL,
	}

	if err := h.billing.Create(c.Request.Context(), record, actorID); err != nil {
		utils.InternalError(c, "Failed to create billing record")
		return
	}
	utils.Success(c, http.StatusCreated, "Billing record created", record)
}

func (h *BillingHandler) ListByResident(c *gin.Context) {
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

	records, err := h.billing.ListByResident(c.Request.Context(), residentID)
	if err != nil {
		utils.InternalError(c, "Failed to list billing records")
		return
	}
	utils.Success(c, http.StatusOK, "Billing records retrieved", records)
}

func (h *BillingHandler) Get(c *gin.Context) {
	id, err := parseObjectID(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "Invalid billing record ID")
		return
	}

	record, err := h.billing.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.NotFound(c, "Billing record not found")
		return
	}

	userID, _ := middleware.GetUserID(c)
	role := middleware.GetRole(c)
	linked := middleware.GetLinkedResidents(c)
	if err := h.resident.CanAccess(c.Request.Context(), role, userID, record.ResidentID, linked); err != nil {
		utils.Forbidden(c, err.Error())
		return
	}

	utils.Success(c, http.StatusOK, "Billing record retrieved", record)
}
