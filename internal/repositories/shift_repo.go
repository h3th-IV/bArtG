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

type ShiftRepository struct {
	col *mongo.Collection
}

func NewShiftRepository(db *Database) *ShiftRepository {
	return &ShiftRepository{col: db.Collection(ColShifts)}
}

func (r *ShiftRepository) Create(ctx context.Context, shift *models.Shift) error {
	now := time.Now()
	shift.CreatedAt = now
	shift.UpdatedAt = now
	shift.Status = models.ShiftStatusScheduled
	shift.Version = 1

	res, err := r.col.InsertOne(ctx, shift)
	if err != nil {
		return err
	}
	shift.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *ShiftRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*models.Shift, error) {
	var shift models.Shift
	err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&shift)
	if err != nil {
		return nil, err
	}
	return &shift, nil
}

func (r *ShiftRepository) ListByUser(ctx context.Context, userID, facilityID primitive.ObjectID) ([]models.Shift, error) {
	opts := options.Find().SetSort(bson.D{{Key: "scheduledStart", Value: -1}})
	cursor, err := r.col.Find(ctx, bson.M{
		"userId":     userID,
		"facilityId": facilityID,
	}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var shifts []models.Shift
	if err := cursor.All(ctx, &shifts); err != nil {
		return nil, err
	}
	return shifts, nil
}

func (r *ShiftRepository) ListByFacility(ctx context.Context, facilityID primitive.ObjectID) ([]models.Shift, error) {
	opts := options.Find().SetSort(bson.D{{Key: "scheduledStart", Value: -1}})
	cursor, err := r.col.Find(ctx, bson.M{"facilityId": facilityID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var shifts []models.Shift
	if err := cursor.All(ctx, &shifts); err != nil {
		return nil, err
	}
	return shifts, nil
}

func (r *ShiftRepository) Update(ctx context.Context, shift *models.Shift) error {
	shift.UpdatedAt = time.Now()
	shift.Version++
	_, err := r.col.ReplaceOne(ctx, bson.M{"_id": shift.ID}, shift)
	return err
}
