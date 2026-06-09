package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	TaskStatusPending    = "pending"
	TaskStatusInProgress = "in_progress"
	TaskStatusCompleted  = "completed"
	TaskStatusCancelled  = "cancelled"
)

// Task represents an assigned care task for a resident.
type Task struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	FacilityID  primitive.ObjectID `bson:"facilityId" json:"facilityId"`
	ResidentID  primitive.ObjectID `bson:"residentId" json:"residentId"`
	AssignedTo  primitive.ObjectID `bson:"assignedTo" json:"assignedTo"`
	Title       string             `bson:"title" json:"title"`
	Description string             `bson:"description,omitempty" json:"description,omitempty"`
	Priority    string             `bson:"priority" json:"priority"`
	Status      string             `bson:"status" json:"status"`
	DueAt       time.Time          `bson:"dueAt" json:"dueAt"`
	CompletedAt *time.Time         `bson:"completedAt,omitempty" json:"completedAt,omitempty"`
	Version     int                `bson:"version" json:"version"`
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt   time.Time          `bson:"updatedAt" json:"updatedAt"`
}
