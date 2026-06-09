package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// BillingRecord represents a billing statement for a resident.
type BillingRecord struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	FacilityID  primitive.ObjectID `bson:"facilityId" json:"facilityId"`
	ResidentID  primitive.ObjectID `bson:"residentId" json:"residentId"`
	Amount      float64            `bson:"amount" json:"amount"`
	PeriodStart time.Time          `bson:"periodStart" json:"periodStart"`
	PeriodEnd   time.Time          `bson:"periodEnd" json:"periodEnd"`
	Status      string             `bson:"status" json:"status"`
	DocumentURL string             `bson:"documentUrl,omitempty" json:"documentUrl,omitempty"`
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
}
