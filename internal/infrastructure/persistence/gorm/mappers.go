package gormadapter

import (
	domainauth "backend-hunting/internal/domain/auth"
	domaincand "backend-hunting/internal/domain/candidature"
	domainjobs "backend-hunting/internal/domain/jobs"
	domainusers "backend-hunting/internal/domain/users"
)

func toUserDomain(m UserModel) domainusers.User {
	return domainusers.User{
		ID:           m.ID,
		Email:        m.Email,
		PasswordHash: m.PasswordHash,
		Role:         domainusers.Role(m.Role),
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}

func toJobDomain(m JobModel) domainjobs.Job {
	return domainjobs.Job{
		ID:          m.ID,
		RecruiterID: m.RecruiterID,
		Title:       m.Title,
		Description: m.Description,
		Location:    m.Location,
		Type:        m.Type,
		Status:      m.Status,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

func toStageDomain(m SelectionStageModel) domainjobs.SelectionStage {
	return domainjobs.SelectionStage{
		ID:         m.ID,
		JobID:      m.JobID,
		Name:       m.Name,
		StageOrder: m.StageOrder,
		CreatedAt:  m.CreatedAt,
	}
}

func toApplicationDomain(m ApplicationModel) domaincand.Application {
	return domaincand.Application{
		ID:             m.ID,
		JobID:          m.JobID,
		CandidateID:    m.CandidateID,
		Status:         domaincand.Status(m.Status),
		CurrentStageID: m.CurrentStageID,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}

func toRefreshTokenDomain(m RefreshTokenModel) domainauth.RefreshToken {
	return domainauth.RefreshToken{
		ID:        m.ID,
		UserID:    m.UserID,
		ExpiresAt: m.ExpiresAt,
		Revoked:   m.Revoked,
		CreatedAt: m.CreatedAt,
	}
}

func toPasswordResetTokenDomain(m PasswordResetTokenModel) domainauth.PasswordResetToken {
	return domainauth.PasswordResetToken{
		ID:        m.ID,
		UserID:    m.UserID,
		Token:     m.Token,
		ExpiresAt: m.ExpiresAt,
		Used:      m.Used,
		CreatedAt: m.CreatedAt,
	}
}
