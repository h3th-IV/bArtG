package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/bArtG/internal/models"
	"github.com/bArtG/internal/repositories"
	"github.com/bArtG/internal/utils"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInactiveAccount    = errors.New("account is inactive")
	ErrInvalidInvite      = errors.New("invalid or expired invite token")
)

type AuthService struct {
	userRepo   *repositories.UserRepository
	familyRepo *repositories.FamilyRepository
	jwt        *utils.JWTManager
	email      *EmailService
	audit      *AuditService
}

func NewAuthService(
	userRepo *repositories.UserRepository,
	familyRepo *repositories.FamilyRepository,
	jwt *utils.JWTManager,
	email *EmailService,
	audit *AuditService,
) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		familyRepo: familyRepo,
		jwt:        jwt,
		email:      email,
		audit:      audit,
	}
}

type LoginResult struct {
	AccessToken  string       `json:"accessToken"`
	RefreshToken string       `json:"refreshToken"`
	User         *models.User `json:"user"`
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*LoginResult, error) {
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrInactiveAccount
	}
	if !utils.CheckPassword(password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	access, refresh, err := s.jwt.GenerateTokenPair(user.ID, user.Role, user.FacilityID.Hex())
	if err != nil {
		return nil, err
	}

	return &LoginResult{AccessToken: access, RefreshToken: refresh, User: user}, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*LoginResult, error) {
	claims, err := s.jwt.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, err
	}

	userID, err := primitive.ObjectIDFromHex(claims.UserID)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrInactiveAccount
	}

	access, refresh, err := s.jwt.GenerateTokenPair(user.ID, user.Role, user.FacilityID.Hex())
	if err != nil {
		return nil, err
	}

	return &LoginResult{AccessToken: access, RefreshToken: refresh, User: user}, nil
}

type FamilyRegisterInput struct {
	Token    string `json:"token" binding:"required"`
	FullName string `json:"fullName" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

func (s *AuthService) RegisterFamily(ctx context.Context, input FamilyRegisterInput) (*LoginResult, error) {
	invite, err := s.familyRepo.FindInviteByToken(ctx, input.Token)
	if err != nil {
		return nil, ErrInvalidInvite
	}

	hash, err := utils.HashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Email:             input.Email,
		PasswordHash:      hash,
		FullName:          input.FullName,
		Role:              models.RoleFamily,
		FacilityID:        invite.FacilityID,
		LinkedResidentIDs: []primitive.ObjectID{invite.ResidentID},
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}
	if err := s.familyRepo.MarkInviteUsed(ctx, invite.ID); err != nil {
		return nil, err
	}

	s.audit.Record(ctx, "create", "users", user.ID.Hex(), user.ID, user.FacilityID, nil, "")

	access, refresh, err := s.jwt.GenerateTokenPair(user.ID, user.Role, user.FacilityID.Hex())
	if err != nil {
		return nil, err
	}

	return &LoginResult{AccessToken: access, RefreshToken: refresh, User: user}, nil
}

func (s *AuthService) CreateFamilyInvite(ctx context.Context, facilityID, residentID primitive.ObjectID, email, residentName, baseURL string) error {
	token, err := generateToken(32)
	if err != nil {
		return err
	}

	invite := &models.FamilyInvite{
		FacilityID: facilityID,
		ResidentID: residentID,
		Email:      email,
		Token:      token,
		ExpiresAt:  time.Now().Add(7 * 24 * time.Hour),
	}
	if err := s.familyRepo.CreateInvite(ctx, invite); err != nil {
		return err
	}

	inviteURL := baseURL + "/family/register?token=" + token
	return s.email.SendFamilyInvite(email, residentName, inviteURL)
}

func generateToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
