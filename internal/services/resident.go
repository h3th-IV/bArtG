package services

import (
	"context"
	"errors"

	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var ErrResidentAccessDenied = errors.New("insufficient permissions to access this resident")
var ErrVersionConflict = errors.New("document version conflict; please sync and retry")

type ResidentService struct {
	repo      *repositories.ResidentRepository
	careRepo  *repositories.CareLogRepository
	taskRepo  *repositories.TaskRepository
	audit     *AuditService
}

func NewResidentService(
	repo *repositories.ResidentRepository,
	careRepo *repositories.CareLogRepository,
	taskRepo *repositories.TaskRepository,
	audit *AuditService,
) *ResidentService {
	return &ResidentService{repo: repo, careRepo: careRepo, taskRepo: taskRepo, audit: audit}
}

func (s *ResidentService) Create(ctx context.Context, resident *models.Resident, actorID primitive.ObjectID) error {
	if err := s.repo.Create(ctx, resident); err != nil {
		return err
	}
	s.audit.Record(ctx, "create", "residents", resident.ID.Hex(), actorID, resident.FacilityID, nil, "")
	return nil
}

func (s *ResidentService) GetByID(ctx context.Context, id primitive.ObjectID) (*models.Resident, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *ResidentService) List(ctx context.Context, facilityID primitive.ObjectID, role string, userID primitive.ObjectID, linkedIDs []primitive.ObjectID) ([]models.Resident, error) {
	switch role {
	case models.RoleAdmin:
		return s.repo.ListByFacility(ctx, facilityID)
	case models.RoleStaff:
		return s.repo.ListByStaff(ctx, userID)
	case models.RoleFamily:
		return s.repo.ListByIDs(ctx, linkedIDs)
	default:
		return nil, ErrResidentAccessDenied
	}
}

// Snapshot returns a read-only overview for the family portal.
type ResidentSnapshot struct {
	Resident       *models.Resident        `json:"resident"`
	RecentMeds     []models.MedicationLog  `json:"recentMedications"`
	RecentDietary  []models.DietaryLog     `json:"recentDietary"`
	RecentActivity []models.ActivityLog    `json:"recentActivity"`
	PendingTasks   []models.Task           `json:"pendingTasks"`
}

func (s *ResidentService) GetSnapshot(ctx context.Context, residentID primitive.ObjectID) (*ResidentSnapshot, error) {
	resident, err := s.repo.FindByID(ctx, residentID)
	if err != nil {
		return nil, err
	}

	meds, _ := s.careRepo.ListMedicationByResident(ctx, residentID, 5)
	dietary, _ := s.careRepo.ListDietaryByResident(ctx, residentID, 5)
	activity, _ := s.careRepo.ListActivityByResident(ctx, residentID, 5)
	tasks, _ := s.taskRepo.ListByResident(ctx, residentID)

	var pending []models.Task
	for _, t := range tasks {
		if t.Status != models.TaskStatusCompleted && t.Status != models.TaskStatusCancelled {
			pending = append(pending, t)
		}
	}

	return &ResidentSnapshot{
		Resident:       resident,
		RecentMeds:     meds,
		RecentDietary:  dietary,
		RecentActivity: activity,
		PendingTasks:   pending,
	}, nil
}

func (s *ResidentService) Update(ctx context.Context, resident *models.Resident, expectedVersion int, actorID primitive.ObjectID) error {
	if err := s.repo.Update(ctx, resident, expectedVersion); err != nil {
		if err == mongo.ErrNoDocuments {
			return ErrVersionConflict
		}
		return err
	}
	s.audit.Record(ctx, "update", "residents", resident.ID.Hex(), actorID, resident.FacilityID, nil, "")
	return nil
}

func (s *ResidentService) CanAccess(ctx context.Context, role string, userID, residentID primitive.ObjectID, linkedIDs []primitive.ObjectID) error {
	resident, err := s.repo.FindByID(ctx, residentID)
	if err != nil {
		return err
	}

	switch role {
	case models.RoleAdmin:
		return nil
	case models.RoleStaff:
		for _, sid := range resident.AssignedStaffIDs {
			if sid == userID {
				return nil
			}
		}
		return ErrResidentAccessDenied
	case models.RoleFamily:
		for _, lid := range linkedIDs {
			if lid == residentID {
				return nil
			}
		}
		return ErrResidentAccessDenied
	default:
		return ErrResidentAccessDenied
	}
}
