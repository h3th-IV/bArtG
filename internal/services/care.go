package services

import (
	"context"

	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CareService struct {
	repo        *repositories.CareLogRepository
	residentRepo *repositories.ResidentRepository
	notif       *NotificationService
	audit       *AuditService
}

func NewCareService(
	repo *repositories.CareLogRepository,
	residentRepo *repositories.ResidentRepository,
	notif *NotificationService,
	audit *AuditService,
) *CareService {
	return &CareService{repo: repo, residentRepo: residentRepo, notif: notif, audit: audit}
}

func (s *CareService) LogMedication(ctx context.Context, log *models.MedicationLog, actorID primitive.ObjectID) error {
	log.LoggedBy = actorID
	if err := s.repo.CreateMedicationLog(ctx, log); err != nil {
		return err
	}
	s.audit.Record(ctx, "create", "medication_logs", log.ID.Hex(), actorID, log.FacilityID, nil, "")

	if log.Status == models.MedStatusMissed {
		resident, err := s.residentRepo.FindByID(ctx, log.ResidentID)
		if err == nil {
			_ = s.notif.SendMedicationMissAlert(ctx, log.FacilityID, resident.FullName, log.MedicationName)
		}
	}
	return nil
}

func (s *CareService) ListMedication(ctx context.Context, residentID primitive.ObjectID, limit int64) ([]models.MedicationLog, error) {
	return s.repo.ListMedicationByResident(ctx, residentID, limit)
}

func (s *CareService) LogDietary(ctx context.Context, log *models.DietaryLog, actorID primitive.ObjectID) error {
	log.LoggedBy = actorID
	if err := s.repo.CreateDietaryLog(ctx, log); err != nil {
		return err
	}
	s.audit.Record(ctx, "create", "dietary_logs", log.ID.Hex(), actorID, log.FacilityID, nil, "")
	return nil
}

func (s *CareService) ListDietary(ctx context.Context, residentID primitive.ObjectID, limit int64) ([]models.DietaryLog, error) {
	return s.repo.ListDietaryByResident(ctx, residentID, limit)
}

func (s *CareService) LogActivity(ctx context.Context, log *models.ActivityLog, actorID primitive.ObjectID) error {
	log.LoggedBy = actorID
	if err := s.repo.CreateActivityLog(ctx, log); err != nil {
		return err
	}
	s.audit.Record(ctx, "create", "activity_logs", log.ID.Hex(), actorID, log.FacilityID, nil, "")
	return nil
}

func (s *CareService) ListActivity(ctx context.Context, residentID primitive.ObjectID, limit int64) ([]models.ActivityLog, error) {
	return s.repo.ListActivityByResident(ctx, residentID, limit)
}
