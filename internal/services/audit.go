package services

import (
	"context"

	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/repositories"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// AuditService records write operations for compliance without blocking request flow.
type AuditService struct {
	repo *repositories.AuditRepository
}

func NewAuditService(repo *repositories.AuditRepository) *AuditService {
	return &AuditService{repo: repo}
}

func (s *AuditService) Record(ctx context.Context, action, resource, resourceID string, userID, facilityID primitive.ObjectID, changes map[string]interface{}, ip string) {
	entry := &models.AuditLog{
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		UserID:     userID,
		FacilityID: facilityID,
		Changes:    changes,
		IPAddress:  ip,
	}
	if err := s.repo.Log(ctx, entry); err != nil {
		log.Error().Err(err).Str("action", action).Str("resource", resource).Msg("failed to write audit log")
	}
}
