package repositories

import (
	"context"
	"time"

	"github.com/bArtG/internal/models"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuditRepository struct {
	col *mongo.Collection
}

func NewAuditRepository(db *Database) *AuditRepository {
	return &AuditRepository{col: db.Collection(ColAuditLogs)}
}

// Log persists an audit entry for compliance. Failures here should not block the main operation.
func (r *AuditRepository) Log(ctx context.Context, entry *models.AuditLog) error {
	entry.Timestamp = time.Now()
	_, err := r.col.InsertOne(ctx, entry)
	return err
}
