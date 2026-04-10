package candidature

import "context"

type ApplicationRepository interface {
	Create(ctx context.Context, app *Application) error
	FindByID(ctx context.Context, id string) (*Application, error)
	FindByJobAndCandidate(ctx context.Context, jobID, candidateID string) (*Application, error)
	ListByCandidate(ctx context.Context, candidateID string) ([]Application, error)
	ListByJob(ctx context.Context, jobID string) ([]Application, error)
	Update(ctx context.Context, app *Application) error
}

type ApplicationHistoryRepository interface {
	Create(ctx context.Context, history *ApplicationStageHistory) error
}
