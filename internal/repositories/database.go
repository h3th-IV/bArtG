package repositories

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Collection names are centralized so we don't scatter magic strings across repositories.
const (
	ColUsers          = "users"
	ColResidents      = "residents"
	ColShifts         = "shifts"
	ColTasks          = "tasks"
	ColMedicationLogs = "medication_logs"
	ColDietaryLogs    = "dietary_logs"
	ColActivityLogs   = "activity_logs"
	ColIncidents      = "incidents"
	ColFamilyMessages = "family_messages"
	ColFamilyInvites  = "family_invites"
	ColMediaFeed      = "media_feed"
	ColNotifications  = "notifications"
	ColBillingRecords = "billing_records"
	ColAuditLogs      = "audit_logs"
)

// Database wraps the MongoDB client and exposes typed collection accessors.
type Database struct {
	client *mongo.Client
	db     *mongo.Database
}

// NewDatabase connects to MongoDB with connection pooling suitable for production workloads.
func NewDatabase(ctx context.Context, uri, dbName string) (*Database, error) {
	opts := options.Client().
		ApplyURI(uri).
		SetMaxPoolSize(50).
		SetMinPoolSize(5).
		SetMaxConnIdleTime(30 * time.Second)

	client, err := mongo.Connect(ctx, opts)
	if err != nil {
		return nil, err
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	return &Database{
		client: client,
		db:     client.Database(dbName),
	}, nil
}

func (d *Database) Collection(name string) *mongo.Collection {
	return d.db.Collection(name)
}

// Disconnect gracefully closes the MongoDB connection during shutdown.
func (d *Database) Disconnect(ctx context.Context) error {
	return d.client.Disconnect(ctx)
}

// EnsureIndexes creates indexes needed for common query patterns and uniqueness constraints.
func (d *Database) EnsureIndexes(ctx context.Context) error {
	userIndexes := []mongo.IndexModel{
		{Keys: map[string]int{"email": 1}, Options: options.Index().SetUnique(true)},
		{Keys: map[string]int{"facilityId": 1, "role": 1}},
	}
	if _, err := d.Collection(ColUsers).Indexes().CreateMany(ctx, userIndexes); err != nil {
		return err
	}

	inviteIndexes := []mongo.IndexModel{
		{Keys: map[string]int{"token": 1}, Options: options.Index().SetUnique(true)},
	}
	if _, err := d.Collection(ColFamilyInvites).Indexes().CreateMany(ctx, inviteIndexes); err != nil {
		return err
	}

	medIndexes := []mongo.IndexModel{
		{Keys: map[string]int{"idempotencyKey": 1}, Options: options.Index().SetUnique(true).SetSparse(true)},
	}
	if _, err := d.Collection(ColMedicationLogs).Indexes().CreateMany(ctx, medIndexes); err != nil {
		return err
	}

	return nil
}
