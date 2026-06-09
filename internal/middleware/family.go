package middleware

import (
	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/repositories"
	"github.com/bArtG/internal/utils"
	"github.com/gin-gonic/gin"
)

// LoadFamilyContext fetches linked resident IDs for family users so access checks work correctly.
func LoadFamilyContext(userRepo *repositories.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := GetRole(c)
		if role != models.RoleFamily {
			c.Next()
			return
		}

		userID, err := GetUserID(c)
		if err != nil {
			utils.Unauthorized(c, "Invalid user context")
			c.Abort()
			return
		}

		user, err := userRepo.FindByID(c.Request.Context(), userID)
		if err != nil {
			utils.Unauthorized(c, "User not found")
			c.Abort()
			return
		}

		c.Set(LinkedResidentIDsKey, user.LinkedResidentIDs)
		c.Next()
	}
}
