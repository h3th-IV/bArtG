package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIResponse is the standard envelope for every endpoint in this API.
// Mobile and web clients depend on this shape, so we never return raw structs at the top level.
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
}

// Success sends a successful response with optional data payload.
func Success(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, APIResponse{
		Success: true,
		Data:    data,
		Message: message,
	})
}

// Error sends a failure response. We intentionally omit stack traces from the message field.
func Error(c *gin.Context, status int, message string) {
	c.JSON(status, APIResponse{
		Success: false,
		Data:    nil,
		Message: message,
	})
}

// BadRequest is a shorthand for 400 responses with validation or input errors.
func BadRequest(c *gin.Context, message string) {
	Error(c, http.StatusBadRequest, message)
}

// Unauthorized is used when JWT is missing, expired, or invalid.
func Unauthorized(c *gin.Context, message string) {
	Error(c, http.StatusUnauthorized, message)
}

// Forbidden is used when the user is authenticated but lacks permission.
func Forbidden(c *gin.Context, message string) {
	Error(c, http.StatusForbidden, message)
}

// NotFound is used when a requested resource does not exist or is out of scope.
func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, message)
}

// InternalError logs should capture details; the client only sees a generic message.
func InternalError(c *gin.Context, message string) {
	Error(c, http.StatusInternalServerError, message)
}
