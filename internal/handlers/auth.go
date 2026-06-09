package handlers

import (
	"errors"
	"net/http"

	"github.com/bArtG/internal/middleware"
	"github.com/bArtG/internal/services"
	"github.com/bArtG/internal/utils"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	auth *services.AuthService
}

func NewAuthHandler(auth *services.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type refreshRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

// Login godoc
// @Summary User login
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body loginRequest true "Login credentials"
// @Success 200 {object} utils.APIResponse
// @Router /api/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	result, err := h.auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) || errors.Is(err, services.ErrInactiveAccount) {
			utils.Unauthorized(c, err.Error())
			return
		}
		utils.InternalError(c, "Login failed")
		return
	}

	utils.Success(c, http.StatusOK, "Login successful", result)
}

// Refresh godoc
// @Summary Refresh access token
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body refreshRequest true "Refresh token"
// @Success 200 {object} utils.APIResponse
// @Router /api/auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	result, err := h.auth.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		utils.Unauthorized(c, "Invalid or expired refresh token")
		return
	}

	utils.Success(c, http.StatusOK, "Token refreshed", result)
}

// RegisterFamily godoc
// @Summary Family member registration via invite
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body services.FamilyRegisterInput true "Registration data"
// @Success 201 {object} utils.APIResponse
// @Router /api/auth/family/register [post]
func (h *AuthHandler) RegisterFamily(c *gin.Context) {
	var req services.FamilyRegisterInput
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	result, err := h.auth.RegisterFamily(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, services.ErrInvalidInvite) {
			utils.BadRequest(c, err.Error())
			return
		}
		utils.InternalError(c, "Registration failed")
		return
	}

	utils.Success(c, http.StatusCreated, "Registration successful", result)
}

type inviteRequest struct {
	ResidentID string `json:"residentId" binding:"required"`
	Email      string `json:"email" binding:"required,email"`
	ResidentName string `json:"residentName" binding:"required"`
	BaseURL    string `json:"baseUrl" binding:"required"`
}

// CreateFamilyInvite godoc
// @Summary Create family portal invite
// @Tags Auth
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} utils.APIResponse
// @Router /api/auth/family/invite [post]
func (h *AuthHandler) CreateFamilyInvite(c *gin.Context) {
	var req inviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	facilityID, err := middleware.GetFacilityID(c)
	if err != nil {
		utils.InternalError(c, "Invalid facility context")
		return
	}

	residentID, err := parseObjectID(req.ResidentID)
	if err != nil {
		utils.BadRequest(c, "Invalid resident ID")
		return
	}

	if err := h.auth.CreateFamilyInvite(c.Request.Context(), facilityID, residentID, req.Email, req.ResidentName, req.BaseURL); err != nil {
		utils.InternalError(c, "Failed to send invite")
		return
	}

	utils.Success(c, http.StatusOK, "Invite sent successfully", nil)
}
