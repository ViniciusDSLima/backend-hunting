package jobs

import "context"

type JobFilters struct {
	Search   string
	Location string
	Type     string
	Status   string
}

type JobRepository interface {
	Create(ctx context.Context, j *Job) error
	Update(ctx context.Context, j *Job) error
	SoftDelete(ctx context.Context, id string) error
	FindByID(ctx context.Context, id string) (*Job, error)
	ListByRecruiter(ctx context.Context, recruiterID string) ([]Job, error)
	Search(ctx context.Context, filters JobFilters) ([]Job, error)
}

type StageRepository interface {
	CreateMany(ctx context.Context, stages []SelectionStage) error
	ListByJob(ctx context.Context, jobID string) ([]SelectionStage, error)
	FindByID(ctx context.Context, id string) (*SelectionStage, error)
	FindFirstByJob(ctx context.Context, jobID string) (*SelectionStage, error)
	FindNextByOrder(ctx context.Context, jobID string, currentOrder int) (*SelectionStage, error)
}
