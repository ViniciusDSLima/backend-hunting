package usecases

import (
	"context"
	"strings"
	"time"

	domainauth "backend-hunting/internal/domain/auth"
	domaintransaction "backend-hunting/internal/domain/transaction"
	domainusers "backend-hunting/internal/domain/users"
	"backend-hunting/internal/shared/apperror"
	"github.com/google/uuid"
)

type AuthService struct {
	Users                 domainusers.UserRepository
	RefreshTokens         domainauth.RefreshTokenRepository
	PasswordResetTokens   domainauth.PasswordResetTokenRepository
	Hasher                domainauth.PasswordHasher
	Tokens                domainauth.TokenManager
	EmailSender           domainauth.EmailSender
	Uow                   domaintransaction.UnitOfWork
	AccessDuration        time.Duration
	RefreshDuration       time.Duration
	PasswordResetDuration time.Duration
}

type AuthTokens struct {
	AccessToken  string
	RefreshToken string
}

// Me retorna o usuário pelo ID (sub do JWT); não expor fora do handler sem remover o hash.
func (s AuthService) Me(ctx context.Context, userID string) (*domainusers.User, error) {
	if userID == "" {
		return nil, apperror.ErrUnauthorized
	}
	u, err := s.Users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, apperror.ErrNotFound
	}
	return u, nil
}

func (s AuthService) UserByID(ctx context.Context, id string) (*domainusers.User, error) {
	if id == "" {
		return nil, apperror.ErrValidation
	}
	u, err := s.Users.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, apperror.ErrNotFound
	}
	return u, nil
}

func (s AuthService) Register(ctx context.Context, email, password, role string) error {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || password == "" {
		return apperror.ErrValidation
	}

	if role != string(domainusers.RoleRecruiter) && role != string(domainusers.RoleCandidate) {
		return apperror.ErrValidation
	}

	existing, err := s.Users.FindByEmail(ctx, email)
	if err != nil {
		return err
	}
	if existing != nil {
		return apperror.ErrConflict
	}

	hash, err := s.Hasher.Hash(password)
	if err != nil {
		return apperror.ErrInternal
	}

	return s.Users.Create(ctx, &domainusers.User{
		ID:           uuid.NewString(),
		Email:        email,
		PasswordHash: hash,
		Role:         domainusers.Role(role),
	})
}

func (s AuthService) Login(ctx context.Context, email, password string) (*AuthTokens, error) {
	user, err := s.Users.FindByEmail(ctx, strings.TrimSpace(strings.ToLower(email)))
	if err != nil {
		return nil, err
	}
	if user == nil || !s.Hasher.Verify(user.PasswordHash, password) {
		return nil, apperror.ErrInvalidCredentials
	}

	return s.issueTokens(ctx, user)
}

func (s AuthService) Refresh(ctx context.Context, refreshToken string) (*AuthTokens, error) {
	claims, err := s.Tokens.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil, apperror.ErrUnauthorized
	}

	stored, err := s.RefreshTokens.FindByID(ctx, claims.TokenID)
	if err != nil {
		return nil, err
	}
	if stored == nil || stored.Revoked || time.Now().After(stored.ExpiresAt) {
		return nil, apperror.ErrUnauthorized
	}

	user, err := s.Users.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, apperror.ErrUnauthorized
	}

	var tokens *AuthTokens
	err = s.Uow.WithTransaction(ctx, func(tx domaintransaction.RepositorySet) error {
		if err := tx.RefreshTokens().RevokeByID(ctx, claims.TokenID); err != nil {
			return err
		}

		newTokens, issueErr := s.issueTokensWithRepos(ctx, user, tx.RefreshTokens())
		if issueErr != nil {
			return issueErr
		}
		tokens = newTokens
		return nil
	})
	if err != nil {
		return nil, err
	}

	return tokens, nil
}

func (s AuthService) Logout(ctx context.Context, refreshToken string) error {
	claims, err := s.Tokens.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil
	}
	return s.RefreshTokens.RevokeByID(ctx, claims.TokenID)
}

func (s AuthService) ForgotPassword(ctx context.Context, email string) error {
	user, err := s.Users.FindByEmail(ctx, strings.TrimSpace(strings.ToLower(email)))
	if err != nil {
		return err
	}
	if user == nil {
		return nil
	}

	token := uuid.NewString()
	reset := &domainauth.PasswordResetToken{
		ID:        uuid.NewString(),
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: time.Now().Add(s.PasswordResetDuration),
	}

	if err := s.PasswordResetTokens.Create(ctx, reset); err != nil {
		return err
	}
	return s.EmailSender.SendPasswordReset(ctx, user.Email, token)
}

func (s AuthService) ResetPassword(ctx context.Context, token, newPassword string) error {
	if newPassword == "" {
		return apperror.ErrValidation
	}

	resetToken, err := s.PasswordResetTokens.FindValidByToken(ctx, token, time.Now())
	if err != nil {
		return err
	}
	if resetToken == nil {
		return apperror.ErrUnauthorized
	}

	hash, err := s.Hasher.Hash(newPassword)
	if err != nil {
		return apperror.ErrInternal
	}

	return s.Uow.WithTransaction(ctx, func(tx domaintransaction.RepositorySet) error {
		if err := tx.Users().UpdatePassword(ctx, resetToken.UserID, hash); err != nil {
			return err
		}
		if err := tx.PasswordResetTokens().MarkUsed(ctx, resetToken.ID); err != nil {
			return err
		}
		return tx.RefreshTokens().RevokeAllByUserID(ctx, resetToken.UserID)
	})
}

func (s AuthService) issueTokens(ctx context.Context, user *domainusers.User) (*AuthTokens, error) {
	return s.issueTokensWithRepos(ctx, user, s.RefreshTokens)
}

func (s AuthService) issueTokensWithRepos(ctx context.Context, user *domainusers.User, repo domainauth.RefreshTokenRepository) (*AuthTokens, error) {
	accessToken, err := s.Tokens.GenerateAccessToken(user.ID, string(user.Role), s.AccessDuration)
	if err != nil {
		return nil, apperror.ErrInternal
	}

	refreshID := uuid.NewString()
	refreshToken, err := s.Tokens.GenerateRefreshToken(user.ID, refreshID, s.RefreshDuration)
	if err != nil {
		return nil, apperror.ErrInternal
	}

	if err := repo.Create(ctx, &domainauth.RefreshToken{
		ID:        refreshID,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(s.RefreshDuration),
		Revoked:   false,
	}); err != nil {
		return nil, err
	}

	return &AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
