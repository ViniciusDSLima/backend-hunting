package transaction

import (
	"context"

	domainauth "backend-hunting/internal/domain/auth"
	domaincand "backend-hunting/internal/domain/candidature"
	domainjobs "backend-hunting/internal/domain/jobs"
	domainusers "backend-hunting/internal/domain/users"
)

type UnitOfWork interface {
	WithTransaction(ctx context.Context, fn func(txRepo RepositorySet) error) error
}

type RepositorySet interface {
	Users() domainusers.UserRepository
	Jobs() domainjobs.JobRepository
	Stages() domainjobs.StageRepository
	Applications() domaincand.ApplicationRepository
	ApplicationHistories() domaincand.ApplicationHistoryRepository
	RefreshTokens() domainauth.RefreshTokenRepository
	PasswordResetTokens() domainauth.PasswordResetTokenRepository
}
