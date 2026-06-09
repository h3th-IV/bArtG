package middleware

import (
	"strings"

	"github.com/bArtG/internal/utils"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	ContextUserID     = "userID"
	ContextRole       = "role"
	ContextFacilityID = "facilityID"
	ContextClaims     = "claims"
)

// AuthMiddleware validates the JWT Bearer token and injects identity into the request context.
func AuthMiddleware(jwt *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			utils.Unauthorized(c, "Authorization header required")
			c.Abort()
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			utils.Unauthorized(c, "Invalid authorization format")
			c.Abort()
			return
		}

		claims, err := jwt.ValidateAccessToken(parts[1])
		if err != nil {
			utils.Unauthorized(c, "Invalid or expired token")
			c.Abort()
			return
		}

		c.Set(ContextClaims, claims)
		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextRole, claims.Role)
		c.Set(ContextFacilityID, claims.FacilityID)
		c.Next()
	}
}

// RoleMiddleware restricts access to users with one of the specified roles.
func RoleMiddleware(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}

	return func(c *gin.Context) {
		role, exists := c.Get(ContextRole)
		if !exists {
			utils.Unauthorized(c, "Authentication required")
			c.Abort()
			return
		}
		if !allowed[role.(string)] {
			utils.Forbidden(c, "Insufficient permissions for this action")
			c.Abort()
			return
		}
		c.Next()
	}
}

// FacilityScopeMiddleware ensures the request facility_id param matches the user's facility.
func FacilityScopeMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userFacility, _ := c.Get(ContextFacilityID)
		paramFacility := c.Param("facilityId")

		if paramFacility != "" && paramFacility != userFacility.(string) {
			utils.Forbidden(c, "Access denied for this facility")
			c.Abort()
			return
		}
		c.Next()
	}
}

// GetUserID extracts the authenticated user's ObjectID from context.
func GetUserID(c *gin.Context) (primitive.ObjectID, error) {
	idStr, _ := c.Get(ContextUserID)
	return primitive.ObjectIDFromHex(idStr.(string))
}

// GetFacilityID extracts the authenticated user's facility ObjectID from context.
func GetFacilityID(c *gin.Context) (primitive.ObjectID, error) {
	idStr, _ := c.Get(ContextFacilityID)
	return primitive.ObjectIDFromHex(idStr.(string))
}

// GetRole returns the authenticated user's role.
func GetRole(c *gin.Context) string {
	role, _ := c.Get(ContextRole)
	return role.(string)
}
