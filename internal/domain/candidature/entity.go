package candidature

import "time"

type Status string

const (
	StatusInProgress Status = "in_progress"
	StatusRejected   Status = "rejected"
	StatusHired      Status = "hired"
)

type Application struct {
	ID             string    `json:"id"`
	JobID          string    `json:"job_id"`
	CandidateID    string    `json:"candidate_id"`
	Status         Status    `json:"status"`
	CurrentStageID string    `json:"current_stage_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ApplicationStageHistory struct {
	ID            string    `json:"id"`
	ApplicationID string    `json:"application_id"`
	StageID       string    `json:"stage_id"`
	Action        string    `json:"action"`
	Notes         string    `json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
}
