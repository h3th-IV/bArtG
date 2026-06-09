package services

import (
	"context"
	"time"

	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TaskService struct {
	repo  *repositories.TaskRepository
	audit *AuditService
}

func NewTaskService(repo *repositories.TaskRepository, audit *AuditService) *TaskService {
	return &TaskService{repo: repo, audit: audit}
}

func (s *TaskService) Create(ctx context.Context, task *models.Task, actorID primitive.ObjectID) error {
	if err := s.repo.Create(ctx, task); err != nil {
		return err
	}
	s.audit.Record(ctx, "create", "tasks", task.ID.Hex(), actorID, task.FacilityID, nil, "")
	return nil
}

func (s *TaskService) List(ctx context.Context, facilityID, userID primitive.ObjectID, role string) ([]models.Task, error) {
	if role == models.RoleAdmin {
		return s.repo.ListByFacility(ctx, facilityID)
	}
	return s.repo.ListByAssignee(ctx, userID, facilityID)
}

func (s *TaskService) GetByID(ctx context.Context, id primitive.ObjectID) (*models.Task, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *TaskService) UpdateStatus(ctx context.Context, taskID primitive.ObjectID, status string, actorID, facilityID primitive.ObjectID) (*models.Task, error) {
	task, err := s.repo.FindByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	task.Status = status
	if status == models.TaskStatusCompleted {
		now := time.Now()
		task.CompletedAt = &now
	}

	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}
	s.audit.Record(ctx, "update", "tasks", task.ID.Hex(), actorID, facilityID, map[string]interface{}{"status": status}, "")
	return task, nil
}

func (s *TaskService) Assign(ctx context.Context, taskID, assigneeID primitive.ObjectID, actorID, facilityID primitive.ObjectID) (*models.Task, error) {
	task, err := s.repo.FindByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	task.AssignedTo = assigneeID
	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}
	s.audit.Record(ctx, "assign", "tasks", task.ID.Hex(), actorID, facilityID, map[string]interface{}{"assignedTo": assigneeID.Hex()}, "")
	return task, nil
}
