package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	NotifTypeMedicationMiss = "medication_miss"
	NotifTypeIncident       = "incident"
	NotifTypeMessage        = "message"
	NotifTypeBilling        = "billing"
	NotifTypeShiftReminder  = "shift_reminder"
	NotifTypeGeneral        = "general"
)

// Notification is an in-app notification for a user.
type Notification struct {
	ID        primitive.ObjectID     `bson:"_id,omitempty" json:"id"`
	UserID    primitive.ObjectID     `bson:"userId" json:"userId"`
	Type      string                 `bson:"type" json:"type"`
	Title     string                 `bson:"title" json:"title"`
	Message   string                 `bson:"message" json:"message"`
	Data      map[string]interface{} `bson:"data,omitempty" json:"data,omitempty"`
	Read      bool                   `bson:"read" json:"read"`
	CreatedAt time.Time              `bson:"createdAt" json:"createdAt"`
}
