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

type CareLogRepository struct {
	medCol      *mongo.Collection
	dietCol     *mongo.Collection
	activityCol *mongo.Collection
}

func NewCareLogRepository(db *Database) *CareLogRepository {
	return &CareLogRepository{
		medCol:      db.Collection(ColMedicationLogs),
		dietCol:     db.Collection(ColDietaryLogs),
		activityCol: db.Collection(ColActivityLogs),
	}
}

// --- Medication Logs ---

func (r *CareLogRepository) CreateMedicationLog(ctx context.Context, log *models.MedicationLog) error {
	now := time.Now()
	log.CreatedAt = now
	log.UpdatedAt = now
	log.Version = 1

	if log.IdempotencyKey != "" {
		existing, err := r.FindMedicationByKey(ctx, log.IdempotencyKey)
		if err == nil {
			*log = *existing
			return nil
		}
		if err != mongo.ErrNoDocuments {
			return err
		}
	}

	res, err := r.medCol.InsertOne(ctx, log)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) && log.IdempotencyKey != "" {
			existing, findErr := r.FindMedicationByKey(ctx, log.IdempotencyKey)
			if findErr == nil {
				*log = *existing
				return nil
			}
		}
		return err
	}
	log.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *CareLogRepository) FindMedicationByKey(ctx context.Context, key string) (*models.MedicationLog, error) {
	var log models.MedicationLog
	err := r.medCol.FindOne(ctx, bson.M{"idempotencyKey": key}).Decode(&log)
	if err != nil {
		return nil, err
	}
	return &log, nil
}

func (r *CareLogRepository) ListMedicationByResident(ctx context.Context, residentID primitive.ObjectID, limit int64) ([]models.MedicationLog, error) {
	opts := options.Find().SetSort(bson.D{{Key: "scheduledAt", Value: -1}}).SetLimit(limit)
	cursor, err := r.medCol.Find(ctx, bson.M{"residentId": residentID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var logs []models.MedicationLog
	if err := cursor.All(ctx, &logs); err != nil {
		return nil, err
	}
	return logs, nil
}

func (r *CareLogRepository) UpdateMedicationLog(ctx context.Context, log *models.MedicationLog) error {
	log.UpdatedAt = time.Now()
	log.Version++
	_, err := r.medCol.ReplaceOne(ctx, bson.M{"_id": log.ID}, log)
	return err
}

// --- Dietary Logs ---

func (r *CareLogRepository) CreateDietaryLog(ctx context.Context, log *models.DietaryLog) error {
	log.CreatedAt = time.Now()
	if log.LoggedAt.IsZero() {
		log.LoggedAt = time.Now()
	}

	if log.IdempotencyKey != "" {
		var existing models.DietaryLog
		err := r.dietCol.FindOne(ctx, bson.M{"idempotencyKey": log.IdempotencyKey}).Decode(&existing)
		if err == nil {
			*log = existing
			return nil
		}
		if err != mongo.ErrNoDocuments {
			return err
		}
	}

	res, err := r.dietCol.InsertOne(ctx, log)
	if err != nil {
		return err
	}
	log.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *CareLogRepository) ListDietaryByResident(ctx context.Context, residentID primitive.ObjectID, limit int64) ([]models.DietaryLog, error) {
	opts := options.Find().SetSort(bson.D{{Key: "loggedAt", Value: -1}}).SetLimit(limit)
	cursor, err := r.dietCol.Find(ctx, bson.M{"residentId": residentID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var logs []models.DietaryLog
	if err := cursor.All(ctx, &logs); err != nil {
		return nil, err
	}
	return logs, nil
}

// --- Activity Logs ---

func (r *CareLogRepository) CreateActivityLog(ctx context.Context, log *models.ActivityLog) error {
	log.CreatedAt = time.Now()
	if log.LoggedAt.IsZero() {
		log.LoggedAt = time.Now()
	}

	if log.IdempotencyKey != "" {
		var existing models.ActivityLog
		err := r.activityCol.FindOne(ctx, bson.M{"idempotencyKey": log.IdempotencyKey}).Decode(&existing)
		if err == nil {
			*log = existing
			return nil
		}
		if err != mongo.ErrNoDocuments {
			return err
		}
	}

	res, err := r.activityCol.InsertOne(ctx, log)
	if err != nil {
		return err
	}
	log.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *CareLogRepository) ListActivityByResident(ctx context.Context, residentID primitive.ObjectID, limit int64) ([]models.ActivityLog, error) {
	opts := options.Find().SetSort(bson.D{{Key: "loggedAt", Value: -1}}).SetLimit(limit)
	cursor, err := r.activityCol.Find(ctx, bson.M{"residentId": residentID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var logs []models.ActivityLog
	if err := cursor.All(ctx, &logs); err != nil {
		return nil, err
	}
	return logs, nil
}
