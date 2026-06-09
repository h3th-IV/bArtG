package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	MedStatusGiven   = "given"
	MedStatusMissed  = "missed"
	MedStatusRefused = "refused"
)

// MedicationLog is a MAR (Medication Administration Record) entry.
type MedicationLog struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	FacilityID     primitive.ObjectID `bson:"facilityId" json:"facilityId"`
	ResidentID     primitive.ObjectID `bson:"residentId" json:"residentId"`
	MedicationName string             `bson:"medicationName" json:"medicationName"`
	Dosage         string             `bson:"dosage" json:"dosage"`
	ScheduledAt    time.Time          `bson:"scheduledAt" json:"scheduledAt"`
	AdministeredAt *time.Time         `bson:"administeredAt,omitempty" json:"administeredAt,omitempty"`
	Status         string             `bson:"status" json:"status"`
	Notes          string             `bson:"notes,omitempty" json:"notes,omitempty"`
	LoggedBy       primitive.ObjectID `bson:"loggedBy" json:"loggedBy"`
	IdempotencyKey string             `bson:"idempotencyKey,omitempty" json:"idempotencyKey,omitempty"`
	Version        int                `bson:"version" json:"version"`
	CreatedAt      time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt      time.Time          `bson:"updatedAt" json:"updatedAt"`
}

// DietaryLog tracks meal intake for a resident.
type DietaryLog struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	FacilityID     primitive.ObjectID `bson:"facilityId" json:"facilityId"`
	ResidentID     primitive.ObjectID `bson:"residentId" json:"residentId"`
	MealType       string             `bson:"mealType" json:"mealType"`
	IntakeLevel    string             `bson:"intakeLevel" json:"intakeLevel"`
	Notes          string             `bson:"notes,omitempty" json:"notes,omitempty"`
	LoggedBy       primitive.ObjectID `bson:"loggedBy" json:"loggedBy"`
	IdempotencyKey string             `bson:"idempotencyKey,omitempty" json:"idempotencyKey,omitempty"`
	LoggedAt       time.Time          `bson:"loggedAt" json:"loggedAt"`
	CreatedAt      time.Time          `bson:"createdAt" json:"createdAt"`
}

// ActivityLog documents daily activities for a resident.
type ActivityLog struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	FacilityID      primitive.ObjectID `bson:"facilityId" json:"facilityId"`
	ResidentID      primitive.ObjectID `bson:"residentId" json:"residentId"`
	ActivityType    string             `bson:"activityType" json:"activityType"`
	Description     string             `bson:"description" json:"description"`
	DurationMinutes int                `bson:"durationMinutes" json:"durationMinutes"`
	LoggedBy        primitive.ObjectID `bson:"loggedBy" json:"loggedBy"`
	IdempotencyKey  string             `bson:"idempotencyKey,omitempty" json:"idempotencyKey,omitempty"`
	LoggedAt        time.Time          `bson:"loggedAt" json:"loggedAt"`
	CreatedAt       time.Time          `bson:"createdAt" json:"createdAt"`
}
