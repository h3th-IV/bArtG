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

type IncidentRepository struct {
	col *mongo.Collection
}

func NewIncidentRepository(db *Database) *IncidentRepository {
	return &IncidentRepository{col: db.Collection(ColIncidents)}
}

func (r *IncidentRepository) Create(ctx context.Context, incident *models.Incident) error {
	now := time.Now()
	incident.CreatedAt = now
	incident.UpdatedAt = now
	incident.ReportedAt = now
	incident.Status = "open"
	incident.Version = 1

	res, err := r.col.InsertOne(ctx, incident)
	if err != nil {
		return err
	}
	incident.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *IncidentRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*models.Incident, error) {
	var incident models.Incident
	err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&incident)
	if err != nil {
		return nil, err
	}
	return &incident, nil
}

func (r *IncidentRepository) ListByFacility(ctx context.Context, facilityID primitive.ObjectID) ([]models.Incident, error) {
	opts := options.Find().SetSort(bson.D{{Key: "reportedAt", Value: -1}})
	cursor, err := r.col.Find(ctx, bson.M{"facilityId": facilityID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var incidents []models.Incident
	if err := cursor.All(ctx, &incidents); err != nil {
		return nil, err
	}
	return incidents, nil
}

func (r *IncidentRepository) ListByResident(ctx context.Context, residentID primitive.ObjectID) ([]models.Incident, error) {
	opts := options.Find().SetSort(bson.D{{Key: "reportedAt", Value: -1}})
	cursor, err := r.col.Find(ctx, bson.M{"residentId": residentID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var incidents []models.Incident
	if err := cursor.All(ctx, &incidents); err != nil {
		return nil, err
	}
	return incidents, nil
}

func (r *IncidentRepository) Update(ctx context.Context, incident *models.Incident) error {
	incident.UpdatedAt = time.Now()
	incident.Version++
	_, err := r.col.ReplaceOne(ctx, bson.M{"_id": incident.ID}, incident)
	return err
}
