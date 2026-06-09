package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// AuditLog records write operations for compliance and troubleshooting.
type AuditLog struct {
	ID         primitive.ObjectID     `bson:"_id,omitempty" json:"id"`
	Action     string                 `bson:"action" json:"action"`
	Resource   string                 `bson:"resource" json:"resource"`
	ResourceID string                 `bson:"resourceId" json:"resourceId"`
	UserID     primitive.ObjectID     `bson:"userId" json:"userId"`
	FacilityID primitive.ObjectID     `bson:"facilityId" json:"facilityId"`
	Changes    map[string]interface{} `bson:"changes,omitempty" json:"changes,omitempty"`
	IPAddress  string                 `bson:"ipAddress,omitempty" json:"ipAddress,omitempty"`
	Timestamp  time.Time              `bson:"timestamp" json:"timestamp"`
}
