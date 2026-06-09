package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	RoleAdmin  = "admin"
	RoleStaff  = "staff"
	RoleFamily = "family"
)

// User represents staff, admin, or family portal accounts.
type User struct {
	ID                primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	Email             string               `bson:"email" json:"email"`
	PasswordHash      string               `bson:"passwordHash" json:"-"`
	FullName          string               `bson:"fullName" json:"fullName"`
	Role              string               `bson:"role" json:"role"`
	FacilityID        primitive.ObjectID   `bson:"facilityId" json:"facilityId"`
	LinkedResidentIDs []primitive.ObjectID `bson:"linkedResidentIds,omitempty" json:"linkedResidentIds,omitempty"`
	IsActive          bool                 `bson:"isActive" json:"isActive"`
	CreatedAt         time.Time            `bson:"createdAt" json:"createdAt"`
	UpdatedAt         time.Time            `bson:"updatedAt" json:"updatedAt"`
}
