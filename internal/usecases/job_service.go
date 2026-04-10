package usecases

import (
	"context"
	"strings"

	domainjobs "backend-hunting/internal/domain/jobs"
	"backend-hunting/internal/shared/apperror"
	"github.com/google/uuid"
)

type JobService struct {
	Jobs   domainjobs.JobRepository
	Stages domainjobs.StageRepository
}

type CreateJobInput struct {
	RecruiterID string
	Title       string
	Description string
	Location    string
	Type        string
	Status      string
	Stages      []string
}

func (s JobService) Create(ctx context.Context, input CreateJobInput) (*domainjobs.Job, error) {
	if input.RecruiterID == "" || strings.TrimSpace(input.Title) == "" {
		return nil, apperror.ErrValidation
	}

	if len(input.Stages) == 0 {
		input.Stages = []string{"Triagem", "Entrevista", "Oferta"}
	}

	job := &domainjobs.Job{
		ID:          uuid.NewString(),
		RecruiterID: input.RecruiterID,
		Title:       strings.TrimSpace(input.Title),
		Description: strings.TrimSpace(input.Description),
		Location:    strings.TrimSpace(input.Location),
		Type:        strings.TrimSpace(input.Type),
		Status:      defaultStatus(input.Status),
	}
	if err := s.Jobs.Create(ctx, job); err != nil {
		return nil, err
	}

	stages := make([]domainjobs.SelectionStage, 0, len(input.Stages))
	for i, name := range input.Stages {
		stages = append(stages, domainjobs.SelectionStage{
			ID:         uuid.NewString(),
			JobID:      job.ID,
			Name:       strings.TrimSpace(name),
			StageOrder: i + 1,
		})
	}
	if err := s.Stages.CreateMany(ctx, stages); err != nil {
		return nil, err
	}

	return job, nil
}

func (s JobService) Update(ctx context.Context, jobID, recruiterID, title, description, location, jobType, status string) (*domainjobs.Job, error) {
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

	job.Title = strings.TrimSpace(title)
	job.Description = strings.TrimSpace(description)
	job.Location = strings.TrimSpace(location)
	job.Type = strings.TrimSpace(jobType)
	job.Status = defaultStatus(status)

	if err := s.Jobs.Update(ctx, job); err != nil {
		return nil, err
	}
	return job, nil
}

func (s JobService) Search(ctx context.Context, filters domainjobs.JobFilters) ([]domainjobs.Job, error) {
	return s.Jobs.Search(ctx, filters)
}

func (s JobService) GetByID(ctx context.Context, id string) (*domainjobs.Job, error) {
	job, err := s.Jobs.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if job == nil {
		return nil, apperror.ErrNotFound
	}
	return job, nil
}

func (s JobService) ListByRecruiter(ctx context.Context, recruiterID string) ([]domainjobs.Job, error) {
	return s.Jobs.ListByRecruiter(ctx, recruiterID)
}

func (s JobService) SoftDelete(ctx context.Context, jobID, recruiterID string) error {
	job, err := s.Jobs.FindByID(ctx, jobID)
	if err != nil {
		return err
	}
	if job == nil {
		return apperror.ErrNotFound
	}
	if job.RecruiterID != recruiterID {
		return apperror.ErrForbidden
	}
	return s.Jobs.SoftDelete(ctx, jobID)
}

func defaultStatus(status string) string {
	if strings.TrimSpace(status) == "" {
		return "open"
	}
	return strings.TrimSpace(status)
}
