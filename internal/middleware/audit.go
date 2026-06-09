package middleware

import (
	"bytes"
	"io"

	"github.com/bArtG/internal/services"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// AuditMiddleware records write operations for compliance on POST/PUT/PATCH/DELETE.
func AuditMiddleware(audit *services.AuditService) gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		if method == "GET" || method == "HEAD" || method == "OPTIONS" {
			c.Next()
			return
		}

		var bodyBytes []byte
		if c.Request.Body != nil {
			bodyBytes, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		c.Next()

		if c.Writer.Status() >= 400 {
			return
		}

		userID, err := GetUserID(c)
		if err != nil {
			return
		}
		facilityID, err := GetFacilityID(c)
		if err != nil {
			return
		}

		audit.Record(c.Request.Context(), method, c.FullPath(), "", userID, facilityID, nil, c.ClientIP())
	}
}

// LinkedResidentIDsKey is the context key for family users' linked residents.
const LinkedResidentIDsKey = "linkedResidentIDs"

// SetLinkedResidents stores linked resident IDs for family role access checks.
func SetLinkedResidents(ids []primitive.ObjectID) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(LinkedResidentIDsKey, ids)
		c.Next()
	}
}

func GetLinkedResidents(c *gin.Context) []primitive.ObjectID {
	val, exists := c.Get(LinkedResidentIDsKey)
	if !exists {
		return nil
	}
	return val.([]primitive.ObjectID)
}
