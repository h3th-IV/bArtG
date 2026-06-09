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

type ResidentRepository struct {
	col *mongo.Collection
}

func NewResidentRepository(db *Database) *ResidentRepository {
	return &ResidentRepository{col: db.Collection(ColResidents)}
}

func (r *ResidentRepository) Create(ctx context.Context, resident *models.Resident) error {
	now := time.Now()
	resident.CreatedAt = now
	resident.UpdatedAt = now
	resident.LastSyncAt = now
	resident.IsActive = true
	resident.Version = 1

	res, err := r.col.InsertOne(ctx, resident)
	if err != nil {
		return err
	}
	resident.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *ResidentRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*models.Resident, error) {
	var resident models.Resident
	err := r.col.FindOne(ctx, bson.M{"_id": id, "isActive": true}).Decode(&resident)
	if err != nil {
		return nil, err
	}
	return &resident, nil
}

func (r *ResidentRepository) ListByFacility(ctx context.Context, facilityID primitive.ObjectID) ([]models.Resident, error) {
	cursor, err := r.col.Find(ctx, bson.M{"facilityId": facilityID, "isActive": true})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var residents []models.Resident
	if err := cursor.All(ctx, &residents); err != nil {
		return nil, err
	}
	return residents, nil
}

func (r *ResidentRepository) ListByStaff(ctx context.Context, staffID primitive.ObjectID) ([]models.Resident, error) {
	cursor, err := r.col.Find(ctx, bson.M{"assignedStaffIds": staffID, "isActive": true})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var residents []models.Resident
	if err := cursor.All(ctx, &residents); err != nil {
		return nil, err
	}
	return residents, nil
}

func (r *ResidentRepository) ListByIDs(ctx context.Context, ids []primitive.ObjectID) ([]models.Resident, error) {
	cursor, err := r.col.Find(ctx, bson.M{"_id": bson.M{"$in": ids}, "isActive": true})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var residents []models.Resident
	if err := cursor.All(ctx, &residents); err != nil {
		return nil, err
	}
	return residents, nil
}

func (r *ResidentRepository) Update(ctx context.Context, resident *models.Resident, expectedVersion int) error {
	resident.UpdatedAt = time.Now()
	resident.LastSyncAt = time.Now()
	resident.Version = expectedVersion + 1

	result, err := r.col.ReplaceOne(ctx, bson.M{
		"_id":     resident.ID,
		"version": expectedVersion,
	}, resident)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}

func (r *ResidentRepository) ListUpdatedSince(ctx context.Context, facilityID primitive.ObjectID, since time.Time) ([]models.Resident, error) {
	opts := options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}})
	cursor, err := r.col.Find(ctx, bson.M{
		"facilityId": facilityID,
		"updatedAt":  bson.M{"$gt": since},
	}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var residents []models.Resident
	if err := cursor.All(ctx, &residents); err != nil {
		return nil, err
	}
	return residents, nil
}
