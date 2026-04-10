package gormadapter

import (
	"context"
	"errors"
	"time"

	domainauth "backend-hunting/internal/domain/auth"
	domaincand "backend-hunting/internal/domain/candidature"
	domainjobs "backend-hunting/internal/domain/jobs"
	domainusers "backend-hunting/internal/domain/users"
	"gorm.io/gorm"
)

type UserRepository struct{ db *gorm.DB }
type JobRepository struct{ db *gorm.DB }
type StageRepository struct{ db *gorm.DB }
type ApplicationRepository struct{ db *gorm.DB }
type ApplicationHistoryRepository struct{ db *gorm.DB }
type RefreshTokenRepository struct{ db *gorm.DB }
type PasswordResetTokenRepository struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) *UserRepository   { return &UserRepository{db: db} }
func NewJobRepository(db *gorm.DB) *JobRepository     { return &JobRepository{db: db} }
func NewStageRepository(db *gorm.DB) *StageRepository { return &StageRepository{db: db} }
func NewApplicationRepository(db *gorm.DB) *ApplicationRepository {
	return &ApplicationRepository{db: db}
}
func NewApplicationHistoryRepository(db *gorm.DB) *ApplicationHistoryRepository {
	return &ApplicationHistoryRepository{db: db}
}
func NewRefreshTokenRepository(db *gorm.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}
func NewPasswordResetTokenRepository(db *gorm.DB) *PasswordResetTokenRepository {
	return &PasswordResetTokenRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *domainusers.User) error {
	return r.db.WithContext(ctx).Create(&UserModel{
		ID:           user.ID,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Role:         string(user.Role),
	}).Error
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domainusers.User, error) {
	var m UserModel
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := toUserDomain(m)
	return &d, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*domainusers.User, error) {
	var m UserModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := toUserDomain(m)
	return &d, nil
}

func (r *UserRepository) UpdatePassword(ctx context.Context, userID, passwordHash string) error {
	return r.db.WithContext(ctx).Model(&UserModel{}).Where("id = ?", userID).Update("password_hash", passwordHash).Error
}

func (r *JobRepository) Create(ctx context.Context, job *domainjobs.Job) error {
	return r.db.WithContext(ctx).Create(&JobModel{
		ID:          job.ID,
		RecruiterID: job.RecruiterID,
		Title:       job.Title,
		Description: job.Description,
		Location:    job.Location,
		Type:        job.Type,
		Status:      job.Status,
	}).Error
}

func (r *JobRepository) Update(ctx context.Context, job *domainjobs.Job) error {
	return r.db.WithContext(ctx).Model(&JobModel{}).Where("id = ?", job.ID).Updates(map[string]any{
		"title":       job.Title,
		"description": job.Description,
		"location":    job.Location,
		"type":        job.Type,
		"status":      job.Status,
	}).Error
}

func (r *JobRepository) SoftDelete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&JobModel{}).Error
}

func (r *JobRepository) FindByID(ctx context.Context, id string) (*domainjobs.Job, error) {
	var m JobModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := toJobDomain(m)
	return &d, nil
}

func (r *JobRepository) ListByRecruiter(ctx context.Context, recruiterID string) ([]domainjobs.Job, error) {
	var rows []JobModel
	if err := r.db.WithContext(ctx).Where("recruiter_id = ?", recruiterID).Order("created_at desc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domainjobs.Job, 0, len(rows))
	for _, row := range rows {
		out = append(out, toJobDomain(row))
	}
	return out, nil
}

func (r *JobRepository) Search(ctx context.Context, filters domainjobs.JobFilters) ([]domainjobs.Job, error) {
	q := r.db.WithContext(ctx).Model(&JobModel{})
	if filters.Search != "" {
		q = q.Where("title ILIKE ? OR description ILIKE ?", "%"+filters.Search+"%", "%"+filters.Search+"%")
	}
	if filters.Location != "" {
		q = q.Where("location ILIKE ?", "%"+filters.Location+"%")
	}
	if filters.Type != "" {
		q = q.Where("type = ?", filters.Type)
	}
	if filters.Status != "" {
		q = q.Where("status = ?", filters.Status)
	}
	var rows []JobModel
	if err := q.Order("created_at desc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domainjobs.Job, 0, len(rows))
	for _, row := range rows {
		out = append(out, toJobDomain(row))
	}
	return out, nil
}

func (r *StageRepository) CreateMany(ctx context.Context, stages []domainjobs.SelectionStage) error {
	rows := make([]SelectionStageModel, 0, len(stages))
	for _, stage := range stages {
		rows = append(rows, SelectionStageModel{
			ID:         stage.ID,
			JobID:      stage.JobID,
			Name:       stage.Name,
			StageOrder: stage.StageOrder,
		})
	}
	return r.db.WithContext(ctx).Create(&rows).Error
}

func (r *StageRepository) ListByJob(ctx context.Context, jobID string) ([]domainjobs.SelectionStage, error) {
	var rows []SelectionStageModel
	if err := r.db.WithContext(ctx).Where("job_id = ?", jobID).Order("stage_order asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domainjobs.SelectionStage, 0, len(rows))
	for _, row := range rows {
		out = append(out, toStageDomain(row))
	}
	return out, nil
}

func (r *StageRepository) FindByID(ctx context.Context, id string) (*domainjobs.SelectionStage, error) {
	var m SelectionStageModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := toStageDomain(m)
	return &d, nil
}

func (r *StageRepository) FindFirstByJob(ctx context.Context, jobID string) (*domainjobs.SelectionStage, error) {
	var m SelectionStageModel
	err := r.db.WithContext(ctx).Where("job_id = ?", jobID).Order("stage_order asc").First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := toStageDomain(m)
	return &d, nil
}

func (r *StageRepository) FindNextByOrder(ctx context.Context, jobID string, currentOrder int) (*domainjobs.SelectionStage, error) {
	var m SelectionStageModel
	err := r.db.WithContext(ctx).Where("job_id = ? AND stage_order > ?", jobID, currentOrder).Order("stage_order asc").First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := toStageDomain(m)
	return &d, nil
}

func (r *ApplicationRepository) Create(ctx context.Context, app *domaincand.Application) error {
	return r.db.WithContext(ctx).Create(&ApplicationModel{
		ID:             app.ID,
		JobID:          app.JobID,
		CandidateID:    app.CandidateID,
		Status:         string(app.Status),
		CurrentStageID: app.CurrentStageID,
	}).Error
}

func (r *ApplicationRepository) FindByID(ctx context.Context, id string) (*domaincand.Application, error) {
	var m ApplicationModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := toApplicationDomain(m)
	return &d, nil
}

func (r *ApplicationRepository) FindByJobAndCandidate(ctx context.Context, jobID, candidateID string) (*domaincand.Application, error) {
	var m ApplicationModel
	err := r.db.WithContext(ctx).Where("job_id = ? AND candidate_id = ?", jobID, candidateID).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := toApplicationDomain(m)
	return &d, nil
}

func (r *ApplicationRepository) ListByCandidate(ctx context.Context, candidateID string) ([]domaincand.Application, error) {
	var rows []ApplicationModel
	if err := r.db.WithContext(ctx).Where("candidate_id = ?", candidateID).Order("created_at desc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domaincand.Application, 0, len(rows))
	for _, row := range rows {
		out = append(out, toApplicationDomain(row))
	}
	return out, nil
}

func (r *ApplicationRepository) ListByJob(ctx context.Context, jobID string) ([]domaincand.Application, error) {
	var rows []ApplicationModel
	if err := r.db.WithContext(ctx).Where("job_id = ?", jobID).Order("created_at asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]domaincand.Application, 0, len(rows))
	for _, row := range rows {
		out = append(out, toApplicationDomain(row))
	}
	return out, nil
}

func (r *ApplicationRepository) Update(ctx context.Context, app *domaincand.Application) error {
	return r.db.WithContext(ctx).Model(&ApplicationModel{}).Where("id = ?", app.ID).Updates(map[string]any{
		"status":           string(app.Status),
		"current_stage_id": app.CurrentStageID,
		"updated_at":       time.Now(),
	}).Error
}

func (r *ApplicationHistoryRepository) Create(ctx context.Context, history *domaincand.ApplicationStageHistory) error {
	return r.db.WithContext(ctx).Create(&ApplicationStageHistoryModel{
		ID:            history.ID,
		ApplicationID: history.ApplicationID,
		StageID:       history.StageID,
		Action:        history.Action,
		Notes:         history.Notes,
		CreatedAt:     history.CreatedAt,
	}).Error
}

func (r *RefreshTokenRepository) Create(ctx context.Context, token *domainauth.RefreshToken) error {
	return r.db.WithContext(ctx).Create(&RefreshTokenModel{
		ID:        token.ID,
		UserID:    token.UserID,
		ExpiresAt: token.ExpiresAt,
		Revoked:   token.Revoked,
	}).Error
}

func (r *RefreshTokenRepository) FindByID(ctx context.Context, id string) (*domainauth.RefreshToken, error) {
	var m RefreshTokenModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := toRefreshTokenDomain(m)
	return &d, nil
}

func (r *RefreshTokenRepository) RevokeByID(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&RefreshTokenModel{}).Where("id = ?", id).Update("revoked", true).Error
}

func (r *RefreshTokenRepository) RevokeAllByUserID(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Model(&RefreshTokenModel{}).Where("user_id = ?", userID).Update("revoked", true).Error
}

func (r *PasswordResetTokenRepository) Create(ctx context.Context, token *domainauth.PasswordResetToken) error {
	return r.db.WithContext(ctx).Create(&PasswordResetTokenModel{
		ID:        token.ID,
		UserID:    token.UserID,
		Token:     token.Token,
		ExpiresAt: token.ExpiresAt,
		Used:      token.Used,
	}).Error
}

func (r *PasswordResetTokenRepository) FindValidByToken(ctx context.Context, token string, now time.Time) (*domainauth.PasswordResetToken, error) {
	var m PasswordResetTokenModel
	err := r.db.WithContext(ctx).Where("token = ? AND used = false AND expires_at > ?", token, now).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d := toPasswordResetTokenDomain(m)
	return &d, nil
}

func (r *PasswordResetTokenRepository) MarkUsed(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&PasswordResetTokenModel{}).Where("id = ?", id).Update("used", true).Error
}
