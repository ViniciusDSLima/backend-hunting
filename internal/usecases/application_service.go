package usecases

import (
	"context"
	"time"

	domaincand "backend-hunting/internal/domain/candidature"
	domainjobs "backend-hunting/internal/domain/jobs"
	domaintransaction "backend-hunting/internal/domain/transaction"
	"backend-hunting/internal/shared/apperror"
	"github.com/google/uuid"
)

type ApplicationService struct {
	Applications domaincand.ApplicationRepository
	Jobs         domainjobs.JobRepository
	Stages       domainjobs.StageRepository
	Uow          domaintransaction.UnitOfWork
}

func (s ApplicationService) ApplyToJob(ctx context.Context, candidateID, jobID string) (*domaincand.Application, error) {
	if candidateID == "" || jobID == "" {
		return nil, apperror.ErrValidation
	}

	job, err := s.Jobs.FindByID(ctx, jobID)
	if err != nil {
		return nil, err
	}
	if job == nil || job.Status != "open" {
		return nil, apperror.ErrNotFound
	}

	existing, err := s.Applications.FindByJobAndCandidate(ctx, jobID, candidateID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, apperror.ErrConflict
	}

	firstStage, err := s.Stages.FindFirstByJob(ctx, jobID)
	if err != nil {
		return nil, err
	}
	if firstStage == nil {
		return nil, apperror.ErrValidation
	}

	app := &domaincand.Application{
		ID:             uuid.NewString(),
		JobID:          jobID,
		CandidateID:    candidateID,
		Status:         domaincand.StatusInProgress,
		CurrentStageID: firstStage.ID,
	}

	err = s.Uow.WithTransaction(ctx, func(tx domaintransaction.RepositorySet) error {
		if err := tx.Applications().Create(ctx, app); err != nil {
			return err
		}
		return tx.ApplicationHistories().Create(ctx, &domaincand.ApplicationStageHistory{
			ID:            uuid.NewString(),
			ApplicationID: app.ID,
			StageID:       firstStage.ID,
			Action:        "applied",
			CreatedAt:     time.Now(),
		})
	})
	if err != nil {
		return nil, err
	}

	return app, nil
}

func (s ApplicationService) ListMyApplications(ctx context.Context, candidateID string) ([]domaincand.Application, error) {
	return s.Applications.ListByCandidate(ctx, candidateID)
}

func (s ApplicationService) ListApplicationsForJob(ctx context.Context, jobID, recruiterID string) ([]domaincand.Application, error) {
	if jobID == "" || recruiterID == "" {
		return nil, apperror.ErrValidation
	}
	job, err := s.Jobs.FindByID(ctx, jobID)
	if err != nil {
		return nil, err
	}
	if job == nil {
		return nil, apperror.ErrNotFound
	}
	if job.RecruiterID != recruiterID {
		return nil, apperror.ErrForbidden
	}
	return s.Applications.ListByJob(ctx, jobID)
}

func (s ApplicationService) StageNameByID(ctx context.Context, stageID string) string {
	if stageID == "" {
		return ""
	}
	st, err := s.Stages.FindByID(ctx, stageID)
	if err != nil || st == nil {
		return ""
	}
	return st.Name
}

func (s ApplicationService) GetByID(ctx context.Context, id string) (*domaincand.Application, error) {
	return s.Applications.FindByID(ctx, id)
}

func (s ApplicationService) AdvanceStage(ctx context.Context, applicationID, recruiterID, notes string) error {
	app, err := s.Applications.FindByID(ctx, applicationID)
	if err != nil {
		return err
	}
	if app == nil {
		return apperror.ErrNotFound
	}

	job, err := s.Jobs.FindByID(ctx, app.JobID)
	if err != nil {
		return err
	}
	if job == nil || job.RecruiterID != recruiterID {
		return apperror.ErrForbidden
	}

	currentStage, err := s.Stages.FindByID(ctx, app.CurrentStageID)
	if err != nil {
		return err
	}
	if currentStage == nil {
		return apperror.ErrNotFound
	}

	nextStage, err := s.Stages.FindNextByOrder(ctx, app.JobID, currentStage.StageOrder)
	if err != nil {
		return err
	}
	if nextStage == nil {
		app.Status = domaincand.StatusHired
	} else {
		app.CurrentStageID = nextStage.ID
	}

	return s.Uow.WithTransaction(ctx, func(tx domaintransaction.RepositorySet) error {
		if err := tx.Applications().Update(ctx, app); err != nil {
			return err
		}
		stageID := currentStage.ID
		if nextStage != nil {
			stageID = nextStage.ID
		}
		return tx.ApplicationHistories().Create(ctx, &domaincand.ApplicationStageHistory{
			ID:            uuid.NewString(),
			ApplicationID: app.ID,
			StageID:       stageID,
			Action:        "advanced",
			Notes:         notes,
			CreatedAt:     time.Now(),
		})
	})
}

func (s ApplicationService) Reject(ctx context.Context, applicationID, recruiterID, notes string) error {
	app, err := s.Applications.FindByID(ctx, applicationID)
	if err != nil {
		return err
	}
	if app == nil {
		return apperror.ErrNotFound
	}

	job, err := s.Jobs.FindByID(ctx, app.JobID)
	if err != nil {
		return err
	}
	if job == nil || job.RecruiterID != recruiterID {
		return apperror.ErrForbidden
	}

	app.Status = domaincand.StatusRejected

	return s.Uow.WithTransaction(ctx, func(tx domaintransaction.RepositorySet) error {
		if err := tx.Applications().Update(ctx, app); err != nil {
			return err
		}
		return tx.ApplicationHistories().Create(ctx, &domaincand.ApplicationStageHistory{
			ID:            uuid.NewString(),
			ApplicationID: app.ID,
			StageID:       app.CurrentStageID,
			Action:        "rejected",
			Notes:         notes,
			CreatedAt:     time.Now(),
		})
	})
}
