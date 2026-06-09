package repositories

import (
	"context"
	"time"

	"github.com/bArtG/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type BillingRepository struct {
	col *mongo.Collection
}

func NewBillingRepository(db *Database) *BillingRepository {
	return &BillingRepository{col: db.Collection(ColBillingRecords)}
}

func (r *BillingRepository) Create(ctx context.Context, record *models.BillingRecord) error {
	record.CreatedAt = time.Now()
	res, err := r.col.InsertOne(ctx, record)
	if err != nil {
		return err
	}
	record.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *BillingRepository) ListByResident(ctx context.Context, residentID primitive.ObjectID) ([]models.BillingRecord, error) {
	opts := options.Find().SetSort(bson.D{{Key: "periodStart", Value: -1}})
	cursor, err := r.col.Find(ctx, bson.M{"residentId": residentID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var records []models.BillingRecord
	if err := cursor.All(ctx, &records); err != nil {
		return nil, err
	}
	return records, nil
}

func (r *BillingRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*models.BillingRecord, error) {
	var record models.BillingRecord
	err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&record)
	if err != nil {
		return nil, err
	}
	return &record, nil
}
