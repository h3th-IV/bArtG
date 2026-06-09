package services

import (
	"context"

	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type IncidentService struct {
	repo         *repositories.IncidentRepository
	residentRepo *repositories.ResidentRepository
	notif        *NotificationService
	audit        *AuditService
}

func NewIncidentService(
	repo *repositories.IncidentRepository,
	residentRepo *repositories.ResidentRepository,
	notif *NotificationService,
	audit *AuditService,
) *IncidentService {
	return &IncidentService{repo: repo, residentRepo: residentRepo, notif: notif, audit: audit}
}

func (s *IncidentService) Create(ctx context.Context, incident *models.Incident, actorID primitive.ObjectID) error {
	incident.ReportedBy = actorID
	if err := s.repo.Create(ctx, incident); err != nil {
		return err
	}
	s.audit.Record(ctx, "create", "incidents", incident.ID.Hex(), actorID, incident.FacilityID, nil, "")

	resident, err := s.residentRepo.FindByID(ctx, incident.ResidentID)
	if err == nil {
		_ = s.notif.SendIncidentAlert(ctx, incident.FacilityID, resident.FullName, incident.Type, incident.Description, incident.Severity)
	}
	return nil
}

func (s *IncidentService) List(ctx context.Context, facilityID primitive.ObjectID, residentID *primitive.ObjectID) ([]models.Incident, error) {
	if residentID != nil {
		return s.repo.ListByResident(ctx, *residentID)
	}
	return s.repo.ListByFacility(ctx, facilityID)
}

func (s *IncidentService) GetByID(ctx context.Context, id primitive.ObjectID) (*models.Incident, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *IncidentService) UpdateStatus(ctx context.Context, id primitive.ObjectID, status string, actorID, facilityID primitive.ObjectID) (*models.Incident, error) {
	incident, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	incident.Status = status
	if err := s.repo.Update(ctx, incident); err != nil {
		return nil, err
	}
	s.audit.Record(ctx, "update", "incidents", incident.ID.Hex(), actorID, facilityID, map[string]interface{}{"status": status}, "")
	return incident, nil
}
