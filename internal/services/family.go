package services

import (
	"context"

	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type FamilyService struct {
	repo  *repositories.FamilyRepository
	audit *AuditService
	notif *NotificationService
}

func NewFamilyService(repo *repositories.FamilyRepository, audit *AuditService, notif *NotificationService) *FamilyService {
	return &FamilyService{repo: repo, audit: audit, notif: notif}
}

func (s *FamilyService) SendMessage(ctx context.Context, msg *models.FamilyMessage) error {
	if err := s.repo.CreateMessage(ctx, msg); err != nil {
		return err
	}
	s.audit.Record(ctx, "create", "family_messages", msg.ID.Hex(), msg.SenderID, msg.FacilityID, nil, "")
	_ = s.notif.Create(ctx, msg.RecipientID, models.NotifTypeMessage,
		"New Message", "You have a new family portal message", nil)
	return nil
}

func (s *FamilyService) ListMessages(ctx context.Context, residentID primitive.ObjectID) ([]models.FamilyMessage, error) {
	return s.repo.ListMessages(ctx, residentID)
}

func (s *FamilyService) MarkMessageRead(ctx context.Context, id primitive.ObjectID) error {
	return s.repo.MarkMessageRead(ctx, id)
}

func (s *FamilyService) ListMediaFeed(ctx context.Context, residentID primitive.ObjectID) ([]models.MediaFeedItem, error) {
	return s.repo.ListMediaByResident(ctx, residentID)
}

func (s *FamilyService) AddMediaItem(ctx context.Context, item *models.MediaFeedItem, actorID primitive.ObjectID) error {
	item.UploadedBy = actorID
	if err := s.repo.CreateMediaItem(ctx, item); err != nil {
		return err
	}
	s.audit.Record(ctx, "create", "media_feed", item.ID.Hex(), actorID, item.FacilityID, nil, "")
	return nil
}
