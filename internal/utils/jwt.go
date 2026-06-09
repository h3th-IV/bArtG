package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TokenClaims carries the identity context we need for RBAC and facility scoping.
type TokenClaims struct {
	UserID     string `json:"user_id"`
	Role       string `json:"role"`
	FacilityID string `json:"facility_id"`
	jwt.RegisteredClaims
}

// JWTManager handles access and refresh token lifecycle.
type JWTManager struct {
	secret     []byte
	expiry     time.Duration
	refreshExp time.Duration
}

func NewJWTManager(secret string, expiry, refreshExp time.Duration) *JWTManager {
	return &JWTManager{
		secret:     []byte(secret),
		expiry:     expiry,
		refreshExp: refreshExp,
	}
}

// GenerateTokenPair issues both access and refresh tokens for a successful login.
func (j *JWTManager) GenerateTokenPair(userID primitive.ObjectID, role, facilityID string) (access, refresh string, err error) {
	access, err = j.generateToken(userID, role, facilityID, j.expiry, "access")
	if err != nil {
		return "", "", err
	}
	refresh, err = j.generateToken(userID, role, facilityID, j.refreshExp, "refresh")
	if err != nil {
		return "", "", err
	}
	return access, refresh, nil
}

func (j *JWTManager) generateToken(userID primitive.ObjectID, role, facilityID string, ttl time.Duration, tokenType string) (string, error) {
	now := time.Now()
	claims := TokenClaims{
		UserID:     userID.Hex(),
		Role:       role,
		FacilityID: facilityID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   tokenType,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secret)
}

// ValidateAccessToken parses and verifies an access token from the Authorization header.
func (j *JWTManager) ValidateAccessToken(tokenStr string) (*TokenClaims, error) {
	return j.validateToken(tokenStr, "access")
}

// ValidateRefreshToken parses and verifies a refresh token for token rotation.
func (j *JWTManager) ValidateRefreshToken(tokenStr string) (*TokenClaims, error) {
	return j.validateToken(tokenStr, "refresh")
}

func (j *JWTManager) validateToken(tokenStr, expectedType string) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &TokenClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return j.secret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	if claims.Subject != expectedType {
		return nil, errors.New("invalid token type")
	}
	return claims, nil
}
