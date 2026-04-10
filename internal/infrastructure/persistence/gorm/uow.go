package gormadapter

import (
	"context"

	domainauth "backend-hunting/internal/domain/auth"
	domaincand "backend-hunting/internal/domain/candidature"
	domainjobs "backend-hunting/internal/domain/jobs"
	domaintransaction "backend-hunting/internal/domain/transaction"
	domainusers "backend-hunting/internal/domain/users"
	"gorm.io/gorm"
)

type UnitOfWork struct {
	db *gorm.DB
}

func NewUnitOfWork(db *gorm.DB) *UnitOfWork {
	return &UnitOfWork{db: db}
}

type RepositorySet struct {
	users         *UserRepository
	jobs          *JobRepository
	stages        *StageRepository
	applications  *ApplicationRepository
	histories     *ApplicationHistoryRepository
	refreshTokens *RefreshTokenRepository
	resetTokens   *PasswordResetTokenRepository
}

func (r RepositorySet) Users() domainusers.UserRepository  { return r.users }
func (r RepositorySet) Jobs() domainjobs.JobRepository     { return r.jobs }
func (r RepositorySet) Stages() domainjobs.StageRepository { return r.stages }
func (r RepositorySet) Applications() domaincand.ApplicationRepository {
	return r.applications
}
func (r RepositorySet) ApplicationHistories() domaincand.ApplicationHistoryRepository {
	return r.histories
}
func (r RepositorySet) RefreshTokens() domainauth.RefreshTokenRepository { return r.refreshTokens }
func (r RepositorySet) PasswordResetTokens() domainauth.PasswordResetTokenRepository {
	return r.resetTokens
}

func (u *UnitOfWork) WithTransaction(ctx context.Context, fn func(txRepo domaintransaction.RepositorySet) error) error {
	return u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		set := RepositorySet{
			users:         NewUserRepository(tx),
			jobs:          NewJobRepository(tx),
			stages:        NewStageRepository(tx),
			applications:  NewApplicationRepository(tx),
			histories:     NewApplicationHistoryRepository(tx),
			refreshTokens: NewRefreshTokenRepository(tx),
			resetTokens:   NewPasswordResetTokenRepository(tx),
		}
		return fn(set)
	})
}
