package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	ShiftStatusScheduled = "scheduled"
	ShiftStatusActive    = "active"
	ShiftStatusCompleted = "completed"
)

// GeoLocation captures clock in/out coordinates for location verification.
type GeoLocation struct {
	Latitude  float64 `bson:"latitude" json:"latitude"`
	Longitude float64 `bson:"longitude" json:"longitude"`
}

// Shift tracks staff schedules and actual clock in/out times.
type Shift struct {
	ID               primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	FacilityID       primitive.ObjectID `bson:"facilityId" json:"facilityId"`
	UserID           primitive.ObjectID `bson:"userId" json:"userId"`
	ScheduledStart   time.Time          `bson:"scheduledStart" json:"scheduledStart"`
	ScheduledEnd     time.Time          `bson:"scheduledEnd" json:"scheduledEnd"`
	ClockInAt        *time.Time         `bson:"clockInAt,omitempty" json:"clockInAt,omitempty"`
	ClockOutAt       *time.Time         `bson:"clockOutAt,omitempty" json:"clockOutAt,omitempty"`
	ClockInLocation  *GeoLocation       `bson:"clockInLocation,omitempty" json:"clockInLocation,omitempty"`
	ClockOutLocation *GeoLocation       `bson:"clockOutLocation,omitempty" json:"clockOutLocation,omitempty"`
	Status           string             `bson:"status" json:"status"`
	Version          int                `bson:"version" json:"version"`
	CreatedAt        time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt        time.Time          `bson:"updatedAt" json:"updatedAt"`
}
