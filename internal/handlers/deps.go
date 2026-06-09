package handlers

import (
	"github.com/bArtG/internal/services"
	"github.com/bArtG/internal/utils"
)

// Deps bundles all services and utilities handlers need.
type Deps struct {
	Auth         *services.AuthService
	Resident     *services.ResidentService
	Shift        *services.ShiftService
	Task         *services.TaskService
	Care         *services.CareService
	Incident     *services.IncidentService
	Family       *services.FamilyService
	Billing      *services.BillingService
	Notification *services.NotificationService
	Sync         *services.SyncService
	Storage      *services.StorageService
	JWT          *utils.JWTManager
}
