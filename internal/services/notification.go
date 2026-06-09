package services

import (
	"context"
	"fmt"

	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// NotificationService coordinates in-app notifications and email alerts.
type NotificationService struct {
	repo     *repositories.NotificationRepository
	userRepo *repositories.UserRepository
	email    *EmailService
}

func NewNotificationService(
	repo *repositories.NotificationRepository,
	userRepo *repositories.UserRepository,
	email *EmailService,
) *NotificationService {
	return &NotificationService{repo: repo, userRepo: userRepo, email: email}
}

func (s *NotificationService) Create(ctx context.Context, userID primitive.ObjectID, notifType, title, message string, data map[string]interface{}) error {
	return s.repo.Create(ctx, &models.Notification{
		UserID:  userID,
		Type:    notifType,
		Title:   title,
		Message: message,
		Data:    data,
	})
}

func (s *NotificationService) List(ctx context.Context, userID primitive.ObjectID, unreadOnly bool) ([]models.Notification, error) {
	return s.repo.ListByUser(ctx, userID, unreadOnly)
}

func (s *NotificationService) MarkRead(ctx context.Context, id, userID primitive.ObjectID) error {
	return s.repo.MarkRead(ctx, id, userID)
}

func (s *NotificationService) MarkAllRead(ctx context.Context, userID primitive.ObjectID) error {
	return s.repo.MarkAllRead(ctx, userID)
}

// sendMedicationAlert sends an email to the facility admin when a medication
// is logged as missed. We use Postmark because of its excellent deliverability
// and template system for healthcare notifications.
func (s *NotificationService) SendMedicationMissAlert(ctx context.Context, facilityID primitive.ObjectID, residentName, medication string) error {
	admins, err := s.userRepo.ListByFacility(ctx, facilityID, models.RoleAdmin)
	if err != nil {
		return err
	}
	for _, admin := range admins {
		_ = s.Create(ctx, admin.ID, models.NotifTypeMedicationMiss,
			"Medication Missed", fmt.Sprintf("Medication missed for %s: %s", residentName, medication), nil)
		_ = s.email.SendMedicationMissAlert(admin.Email, residentName, medication)
	}
	return nil
}

func (s *NotificationService) SendIncidentAlert(ctx context.Context, facilityID primitive.ObjectID, residentName, incidentType, description string, severity string) error {
	admins, err := s.userRepo.ListByFacility(ctx, facilityID, models.RoleAdmin)
	if err != nil {
		return err
	}
	for _, admin := range admins {
		_ = s.Create(ctx, admin.ID, models.NotifTypeIncident,
			"Incident Reported", fmt.Sprintf("Incident for %s: %s", residentName, incidentType), nil)
		if severity == "high" || severity == "critical" {
			_ = s.email.SendEmergencyIncidentAlert(admin.Email, residentName, incidentType, description)
		}
	}
	return nil
}
