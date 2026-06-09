package services

import (
	"context"
	"errors"
	"time"

	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ErrShiftNotOwned = errors.New("shift does not belong to this user")
var ErrAlreadyClockedIn = errors.New("already clocked in")
var ErrNotClockedIn = errors.New("not clocked in")

type ShiftService struct {
	repo  *repositories.ShiftRepository
	audit *AuditService
}

func NewShiftService(repo *repositories.ShiftRepository, audit *AuditService) *ShiftService {
	return &ShiftService{repo: repo, audit: audit}
}

func (s *ShiftService) Create(ctx context.Context, shift *models.Shift, actorID primitive.ObjectID) error {
	if err := s.repo.Create(ctx, shift); err != nil {
		return err
	}
	s.audit.Record(ctx, "create", "shifts", shift.ID.Hex(), actorID, shift.FacilityID, nil, "")
	return nil
}

func (s *ShiftService) List(ctx context.Context, facilityID, userID primitive.ObjectID, role string) ([]models.Shift, error) {
	if role == models.RoleAdmin {
		return s.repo.ListByFacility(ctx, facilityID)
	}
	return s.repo.ListByUser(ctx, userID, facilityID)
}

func (s *ShiftService) ClockIn(ctx context.Context, shiftID, userID primitive.ObjectID, location *models.GeoLocation) (*models.Shift, error) {
	shift, err := s.repo.FindByID(ctx, shiftID)
	if err != nil {
		return nil, err
	}
	if shift.UserID != userID {
		return nil, ErrShiftNotOwned
	}
	if shift.ClockInAt != nil {
		return nil, ErrAlreadyClockedIn
	}

	now := time.Now()
	shift.ClockInAt = &now
	shift.ClockInLocation = location
	shift.Status = models.ShiftStatusActive

	if err := s.repo.Update(ctx, shift); err != nil {
		return nil, err
	}
	s.audit.Record(ctx, "clock_in", "shifts", shift.ID.Hex(), userID, shift.FacilityID, nil, "")
	return shift, nil
}

func (s *ShiftService) ClockOut(ctx context.Context, shiftID, userID primitive.ObjectID, location *models.GeoLocation) (*models.Shift, error) {
	shift, err := s.repo.FindByID(ctx, shiftID)
	if err != nil {
		return nil, err
	}
	if shift.UserID != userID {
		return nil, ErrShiftNotOwned
	}
	if shift.ClockInAt == nil {
		return nil, ErrNotClockedIn
	}
	if shift.ClockOutAt != nil {
		return shift, nil
	}

	now := time.Now()
	shift.ClockOutAt = &now
	shift.ClockOutLocation = location
	shift.Status = models.ShiftStatusCompleted

	if err := s.repo.Update(ctx, shift); err != nil {
		return nil, err
	}
	s.audit.Record(ctx, "clock_out", "shifts", shift.ID.Hex(), userID, shift.FacilityID, nil, "")
	return shift, nil
}
