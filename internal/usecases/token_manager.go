package usecases

import (
	"time"

	domainauth "backend-hunting/internal/domain/auth"
	"backend-hunting/internal/shared/security"
)

type TokenManagerAdapter struct {
	JWT security.JWTManager
}

func (t TokenManagerAdapter) GenerateAccessToken(userID, role string, duration time.Duration) (string, error) {
	return t.JWT.GenerateAccessToken(userID, role, duration)
}

func (t TokenManagerAdapter) GenerateRefreshToken(userID, tokenID string, duration time.Duration) (string, error) {
	return t.JWT.GenerateRefreshToken(userID, tokenID, duration)
}

func (t TokenManagerAdapter) ParseAccessToken(tokenString string) (*domainauth.AccessTokenClaims, error) {
	claims, err := t.JWT.ParseAccessToken(tokenString)
	if err != nil {
		return nil, err
	}
	return &domainauth.AccessTokenClaims{UserID: claims.UserID, Role: claims.Role}, nil
}

func (t TokenManagerAdapter) ParseRefreshToken(tokenString string) (*domainauth.RefreshTokenClaims, error) {
	claims, err := t.JWT.ParseRefreshToken(tokenString)
	if err != nil {
		return nil, err
	}
	return &domainauth.RefreshTokenClaims{UserID: claims.UserID, TokenID: claims.TokenID}, nil
}
