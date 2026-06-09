package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// FamilyMessage enables secure messaging between family members and facility staff.
type FamilyMessage struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	FacilityID  primitive.ObjectID `bson:"facilityId" json:"facilityId"`
	ResidentID  primitive.ObjectID `bson:"residentId" json:"residentId"`
	SenderID    primitive.ObjectID `bson:"senderId" json:"senderId"`
	RecipientID primitive.ObjectID `bson:"recipientId" json:"recipientId"`
	Content     string             `bson:"content" json:"content"`
	Attachments []Attachment       `bson:"attachments,omitempty" json:"attachments,omitempty"`
	ReadAt      *time.Time         `bson:"readAt,omitempty" json:"readAt,omitempty"`
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
}

// FamilyInvite supports the invite-based family registration flow.
type FamilyInvite struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	FacilityID primitive.ObjectID `bson:"facilityId" json:"facilityId"`
	ResidentID primitive.ObjectID `bson:"residentId" json:"residentId"`
	Email      string             `bson:"email" json:"email"`
	Token      string             `bson:"token" json:"-"`
	ExpiresAt  time.Time          `bson:"expiresAt" json:"expiresAt"`
	Used       bool               `bson:"used" json:"used"`
	CreatedAt  time.Time          `bson:"createdAt" json:"createdAt"`
}

// MediaFeedItem represents a photo or video shared with family members.
type MediaFeedItem struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	FacilityID primitive.ObjectID `bson:"facilityId" json:"facilityId"`
	ResidentID primitive.ObjectID `bson:"residentId" json:"residentId"`
	URL        string             `bson:"url" json:"url"`
	MediaType  string             `bson:"mediaType" json:"mediaType"`
	Caption    string             `bson:"caption,omitempty" json:"caption,omitempty"`
	UploadedBy primitive.ObjectID `bson:"uploadedBy" json:"uploadedBy"`
	CreatedAt  time.Time          `bson:"createdAt" json:"createdAt"`
}
