package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/bArtG/docs"
	"github.com/bArtG/internal/config"
	"github.com/bArtG/internal/handlers"
	"github.com/bArtG/internal/repositories"
	"github.com/bArtG/internal/routes"
	"github.com/bArtG/internal/services"
	"github.com/bArtG/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// @title Shades Place API
// @version 1.0
// @description Care Management & Family Portal backend for Shades Place Assisted Living
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	_ = godotenv.Load()

	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	cfg := config.Load()
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db, err := repositories.NewDatabase(ctx, cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to MongoDB")
	}
	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := db.Disconnect(shutdownCtx); err != nil {
			log.Error().Err(err).Msg("failed to disconnect MongoDB")
		}
	}()

	if err := db.EnsureIndexes(ctx); err != nil {
		log.Fatal().Err(err).Msg("failed to ensure database indexes")
	}

	// Repositories
	userRepo := repositories.NewUserRepository(db)
	residentRepo := repositories.NewResidentRepository(db)
	shiftRepo := repositories.NewShiftRepository(db)
	taskRepo := repositories.NewTaskRepository(db)
	careRepo := repositories.NewCareLogRepository(db)
	incidentRepo := repositories.NewIncidentRepository(db)
	familyRepo := repositories.NewFamilyRepository(db)
	notifRepo := repositories.NewNotificationRepository(db)
	billingRepo := repositories.NewBillingRepository(db)
	auditRepo := repositories.NewAuditRepository(db)

	// Services
	jwtManager := utils.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiry, cfg.RefreshExp)
	emailSvc := services.NewEmailService(cfg.PostmarkKey, cfg.PostmarkFrom)
	auditSvc := services.NewAuditService(auditRepo)
	notifSvc := services.NewNotificationService(notifRepo, userRepo, emailSvc)

	storageSvc, err := services.NewStorageService(cfg.AWSRegion, cfg.AWSBucket, cfg.AWSAccessKey, cfg.AWSSecretKey)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to initialize storage service")
	}

	authSvc := services.NewAuthService(userRepo, familyRepo, jwtManager, emailSvc, auditSvc)
	residentSvc := services.NewResidentService(residentRepo, careRepo, taskRepo, auditSvc)
	shiftSvc := services.NewShiftService(shiftRepo, auditSvc)
	taskSvc := services.NewTaskService(taskRepo, auditSvc)
	careSvc := services.NewCareService(careRepo, residentRepo, notifSvc, auditSvc)
	incidentSvc := services.NewIncidentService(incidentRepo, residentRepo, notifSvc, auditSvc)
	familySvc := services.NewFamilyService(familyRepo, auditSvc, notifSvc)
	billingSvc := services.NewBillingService(billingRepo, residentRepo, userRepo, notifSvc, emailSvc, auditSvc)
	syncSvc := services.NewSyncService(residentRepo, taskRepo)

	deps := &handlers.Deps{
		Auth:         authSvc,
		Resident:     residentSvc,
		Shift:        shiftSvc,
		Task:         taskSvc,
		Care:         careSvc,
		Incident:     incidentSvc,
		Family:       familySvc,
		Billing:      billingSvc,
		Notification: notifSvc,
		Sync:         syncSvc,
		Storage:      storageSvc,
		JWT:          jwtManager,
	}

	r := gin.New()
	r.Use(gin.Recovery())
	routes.Setup(r, cfg, deps, auditSvc, userRepo)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info().Str("port", cfg.Port).Str("env", cfg.Env).Msg("starting server")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down server")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal().Err(err).Msg("server forced to shutdown")
	}
	log.Info().Msg("server exited gracefully")
}


// seed db here; later TODO