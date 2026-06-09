package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Resident represents a resident in the facility.
// We keep medical history minimal for privacy reasons.
type Resident struct {
	ID               primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	FacilityID       primitive.ObjectID   `bson:"facilityId" json:"facilityId"`
	FullName         string               `bson:"fullName" json:"fullName"`
	DateOfBirth      time.Time            `bson:"dateOfBirth" json:"dateOfBirth"`
	RoomNumber       string               `bson:"roomNumber" json:"roomNumber"`
	AssignedStaffIDs []primitive.ObjectID `bson:"assignedStaffIds,omitempty" json:"assignedStaffIds,omitempty"`
	EmergencyContact string               `bson:"emergencyContact,omitempty" json:"emergencyContact,omitempty"`
	PhotoURL         string               `bson:"photoUrl,omitempty" json:"photoUrl,omitempty"`
	MedicalNotes     string               `bson:"medicalNotes,omitempty" json:"medicalNotes,omitempty"`
	IsActive         bool                 `bson:"isActive" json:"isActive"`
	Version          int                  `bson:"version" json:"version"`
	LastSyncAt       time.Time            `bson:"lastSyncAt" json:"lastSyncAt"`
	CreatedAt        time.Time            `bson:"createdAt" json:"createdAt"`
	UpdatedAt        time.Time            `bson:"updatedAt" json:"updatedAt"`
}
