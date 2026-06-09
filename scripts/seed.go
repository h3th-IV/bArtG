// Seed script creates a default admin user and facility for local development.
// Run with: go run scripts/seed.go
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/bArtG/internal/config"
	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/repositories"
	"github.com/bArtG/internal/utils"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db, err := repositories.NewDatabase(ctx, cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to connect: %v\n", err)
		os.Exit(1)
	}
	defer db.Disconnect(ctx)

	userRepo := repositories.NewUserRepository(db)

	// Use a fixed facility ID so re-running seed is idempotent per email.
	facilityID := primitive.NewObjectID()

	existing, err := userRepo.FindByEmail(ctx, "admin@shadesplace.com")
	if err == nil {
		fmt.Printf("Admin already exists (id=%s, facility=%s)\n", existing.ID.Hex(), existing.FacilityID.Hex())
		return
	}

	hash, err := utils.HashPassword("Admin123!")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to hash password: %v\n", err)
		os.Exit(1)
	}

	admin := &models.User{
		Email:        "admin@shadesplace.com",
		PasswordHash: hash,
		FullName:     "System Administrator",
		Role:         models.RoleAdmin,
		FacilityID:   facilityID,
	}

	if err := userRepo.Create(ctx, admin); err != nil {
		fmt.Fprintf(os.Stderr, "failed to create admin: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Seed complete!")
	fmt.Printf("  Admin email:    admin@shadesplace.com\n")
	fmt.Printf("  Admin password: Admin123!\n")
	fmt.Printf("  Facility ID:    %s\n", facilityID.Hex())
}
