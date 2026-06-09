package services

import (
	"context"
	"fmt"
	"time"

	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BillingService struct {
	repo         *repositories.BillingRepository
	residentRepo *repositories.ResidentRepository
	userRepo     *repositories.UserRepository
	notif        *NotificationService
	email        *EmailService
	audit        *AuditService
}

func NewBillingService(
	repo *repositories.BillingRepository,
	residentRepo *repositories.ResidentRepository,
	userRepo *repositories.UserRepository,
	notif *NotificationService,
	email *EmailService,
	audit *AuditService,
) *BillingService {
	return &BillingService{
		repo:         repo,
		residentRepo: residentRepo,
		userRepo:     userRepo,
		notif:        notif,
		email:        email,
		audit:        audit,
	}
}

func (s *BillingService) Create(ctx context.Context, record *models.BillingRecord, actorID primitive.ObjectID) error {
	if err := s.repo.Create(ctx, record); err != nil {
		return err
	}
	s.audit.Record(ctx, "create", "billing_records", record.ID.Hex(), actorID, record.FacilityID, nil, "")

	resident, err := s.residentRepo.FindByID(ctx, record.ResidentID)
	if err != nil {
		return nil
	}

	familyUsers, err := s.userRepo.ListByFacility(ctx, record.FacilityID, models.RoleFamily)
	if err != nil {
		return nil
	}

	period := record.PeriodStart.Format("January 2006")
	for _, user := range familyUsers {
		for _, rid := range user.LinkedResidentIDs {
			if rid == record.ResidentID {
				_ = s.notif.Create(ctx, user.ID, models.NotifTypeBilling,
					"Billing Statement", fmt.Sprintf("New statement for %s", resident.FullName), nil)
				_ = s.email.SendMonthlyBilling(user.Email, resident.FullName, period, record.Amount)
			}
		}
	}
	return nil
}

func (s *BillingService) ListByResident(ctx context.Context, residentID primitive.ObjectID) ([]models.BillingRecord, error) {
	return s.repo.ListByResident(ctx, residentID)
}

func (s *BillingService) GetByID(ctx context.Context, id primitive.ObjectID) (*models.BillingRecord, error) {
	return s.repo.FindByID(ctx, id)
}

// SyncPayload bundles changes since last sync for offline client reconciliation.
type SyncPayload struct {
	Residents []models.Resident `json:"residents"`
	Tasks     []models.Task     `json:"tasks"`
	SyncedAt  time.Time         `json:"syncedAt"`
}

type SyncService struct {
	residentRepo *repositories.ResidentRepository
	taskRepo     *repositories.TaskRepository
}

func NewSyncService(residentRepo *repositories.ResidentRepository, taskRepo *repositories.TaskRepository) *SyncService {
	return &SyncService{residentRepo: residentRepo, taskRepo: taskRepo}
}

func (s *SyncService) SyncSince(ctx context.Context, facilityID primitive.ObjectID, since time.Time) (*SyncPayload, error) {
	residents, err := s.residentRepo.ListUpdatedSince(ctx, facilityID, since)
	if err != nil {
		return nil, err
	}
	tasks, err := s.taskRepo.ListUpdatedSince(ctx, facilityID, since)
	if err != nil {
		return nil, err
	}
	return &SyncPayload{
		Residents: residents,
		Tasks:     tasks,
		SyncedAt:  time.Now(),
	}, nil
}
