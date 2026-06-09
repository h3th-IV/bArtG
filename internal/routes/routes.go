package routes

import (
	"github.com/bArtG/internal/config"
	"github.com/bArtG/internal/handlers"
	"github.com/bArtG/internal/middleware"
	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/repositories"
	"github.com/bArtG/internal/services"
	"github.com/bArtG/internal/utils"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Setup registers all API routes and middleware on the Gin engine.
func Setup(r *gin.Engine, cfg *config.Config, deps *handlers.Deps, audit *services.AuditService, userRepo *repositories.UserRepository) {
	r.Use(middleware.RequestLogger())
	r.Use(middleware.CORS(cfg.CORSOrigins))
	r.Use(middleware.RateLimit(cfg.RateLimit))

	r.GET("/health", handlers.Health)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api")

	// --- Public auth routes ---
	authH := handlers.NewAuthHandler(deps.Auth)
	auth := api.Group("/auth")
	{
		auth.POST("/login", authH.Login)
		auth.POST("/refresh", authH.Refresh)
		auth.POST("/family/register", authH.RegisterFamily)
	}

	// --- Protected routes ---
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(deps.JWT))
	protected.Use(middleware.LoadFamilyContext(userRepo))
	protected.Use(middleware.AuditMiddleware(audit))
	{
		// Auth (admin invite)
		protected.POST("/auth/family/invite",
			middleware.RoleMiddleware(models.RoleAdmin),
			authH.CreateFamilyInvite,
		)

		residentH := handlers.NewResidentHandler(deps.Resident)
		residents := protected.Group("/residents")
		{
			residents.POST("", middleware.RoleMiddleware(models.RoleAdmin), residentH.Create)
			residents.GET("", residentH.List)
			residents.GET("/:id", residentH.Get)
			residents.GET("/:id/snapshot", residentH.Snapshot)
			residents.PUT("/:id", middleware.RoleMiddleware(models.RoleAdmin, models.RoleStaff), residentH.Update)
		}

		shiftH := handlers.NewShiftHandler(deps.Shift)
		shifts := protected.Group("/shifts")
		{
			shifts.POST("", middleware.RoleMiddleware(models.RoleAdmin), shiftH.Create)
			shifts.GET("", shiftH.List)
			shifts.POST("/:id/clock-in", middleware.RoleMiddleware(models.RoleStaff), shiftH.ClockIn)
			shifts.POST("/:id/clock-out", middleware.RoleMiddleware(models.RoleStaff), shiftH.ClockOut)
		}

		taskH := handlers.NewTaskHandler(deps.Task, deps.Resident)
		tasks := protected.Group("/tasks")
		{
			tasks.POST("", middleware.RoleMiddleware(models.RoleAdmin, models.RoleStaff), taskH.Create)
			tasks.GET("", taskH.List)
			tasks.PATCH("/:id/status", middleware.RoleMiddleware(models.RoleAdmin, models.RoleStaff), taskH.UpdateStatus)
			tasks.PATCH("/:id/assign", middleware.RoleMiddleware(models.RoleAdmin), taskH.Assign)
		}

		careH := handlers.NewCareHandler(deps.Care, deps.Resident)
		care := protected.Group("/care")
		{
			care.POST("/medications", middleware.RoleMiddleware(models.RoleAdmin, models.RoleStaff), careH.LogMedication)
			care.GET("/medications/:residentId", careH.ListMedication)
			care.POST("/dietary", middleware.RoleMiddleware(models.RoleAdmin, models.RoleStaff), careH.LogDietary)
			care.GET("/dietary/:residentId", careH.ListDietary)
			care.POST("/activities", middleware.RoleMiddleware(models.RoleAdmin, models.RoleStaff), careH.LogActivity)
			care.GET("/activities/:residentId", careH.ListActivity)
		}

		incidentH := handlers.NewIncidentHandler(deps.Incident, deps.Resident)
		incidents := protected.Group("/incidents")
		{
			incidents.POST("", middleware.RoleMiddleware(models.RoleAdmin, models.RoleStaff), incidentH.Create)
			incidents.GET("", incidentH.List)
			incidents.PATCH("/:id/status", middleware.RoleMiddleware(models.RoleAdmin), incidentH.UpdateStatus)
		}

		familyH := handlers.NewFamilyHandler(deps.Family, deps.Resident)
		family := protected.Group("/family")
		{
			family.POST("/messages", familyH.SendMessage)
			family.GET("/messages/:residentId", familyH.ListMessages)
			family.PATCH("/messages/:id/read", familyH.MarkMessageRead)
			family.GET("/media/:residentId", familyH.ListMediaFeed)
			family.POST("/media", middleware.RoleMiddleware(models.RoleAdmin, models.RoleStaff), familyH.AddMedia)
		}

		billingH := handlers.NewBillingHandler(deps.Billing, deps.Resident)
		billing := protected.Group("/billing")
		{
			billing.POST("", middleware.RoleMiddleware(models.RoleAdmin), billingH.Create)
			billing.GET("/resident/:residentId", billingH.ListByResident)
			billing.GET("/:id", billingH.Get)
		}

		notifH := handlers.NewNotificationHandler(deps.Notification)
		notifications := protected.Group("/notifications")
		{
			notifications.GET("", notifH.List)
			notifications.PATCH("/:id/read", notifH.MarkRead)
			notifications.PATCH("/read-all", notifH.MarkAllRead)
		}

		syncH := handlers.NewSyncHandler(deps.Sync)
		protected.GET("/sync", middleware.RoleMiddleware(models.RoleAdmin, models.RoleStaff), syncH.Sync)

		uploadH := handlers.NewUploadHandler(deps.Storage)
		protected.POST("/upload", uploadH.Upload)
	}

	// Fallback for unknown routes
	r.NoRoute(func(c *gin.Context) {
		utils.NotFound(c, "Endpoint not found")
	})
}
