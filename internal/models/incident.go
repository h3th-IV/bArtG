package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Attachment holds a reference to an uploaded file in S3.
type Attachment struct {
	URL      string `bson:"url" json:"url"`
	FileType string `bson:"fileType" json:"fileType"`
	FileName string `bson:"fileName" json:"fileName"`
}

// Incident represents an emergency or notable incident report.
type Incident struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	FacilityID  primitive.ObjectID `bson:"facilityId" json:"facilityId"`
	ResidentID  primitive.ObjectID `bson:"residentId" json:"residentId"`
	Type        string             `bson:"type" json:"type"`
	Description string             `bson:"description" json:"description"`
	Severity    string             `bson:"severity" json:"severity"`
	Attachments []Attachment       `bson:"attachments,omitempty" json:"attachments,omitempty"`
	ReportedBy  primitive.ObjectID `bson:"reportedBy" json:"reportedBy"`
	Status      string             `bson:"status" json:"status"`
	Version     int                `bson:"version" json:"version"`
	ReportedAt  time.Time          `bson:"reportedAt" json:"reportedAt"`
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt   time.Time          `bson:"updatedAt" json:"updatedAt"`
}
