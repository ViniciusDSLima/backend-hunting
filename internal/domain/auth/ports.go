package auth

import (
	"context"
	"time"
)

type RefreshTokenRepository interface {
	Create(ctx context.Context, token *RefreshToken) error
	FindByID(ctx context.Context, id string) (*RefreshToken, error)
	RevokeByID(ctx context.Context, id string) error
	RevokeAllByUserID(ctx context.Context, userID string) error
}

type PasswordResetTokenRepository interface {
	Create(ctx context.Context, token *PasswordResetToken) error
	FindValidByToken(ctx context.Context, token string, now time.Time) (*PasswordResetToken, error)
	MarkUsed(ctx context.Context, id string) error
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hash, password string) bool
}

type AccessTokenClaims struct {
	UserID string
	Role   string
}

type RefreshTokenClaims struct {
	UserID  string
	TokenID string
}

type TokenManager interface {
	GenerateAccessToken(userID, role string, duration time.Duration) (string, error)
	GenerateRefreshToken(userID, tokenID string, duration time.Duration) (string, error)
	ParseAccessToken(tokenString string) (*AccessTokenClaims, error)
	ParseRefreshToken(tokenString string) (*RefreshTokenClaims, error)
}

type EmailSender interface {
	SendPasswordReset(ctx context.Context, email, token string) error
}
