package gormadapter

import (
	"time"

	"gorm.io/gorm"
)

type UserModel struct {
	ID           string `gorm:"primaryKey;type:uuid"`
	Email        string `gorm:"uniqueIndex;not null"`
	PasswordHash string `gorm:"not null"`
	Role         string `gorm:"not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type JobModel struct {
	ID          string `gorm:"primaryKey;type:uuid"`
	RecruiterID string `gorm:"index;type:uuid;not null"`
	Title       string `gorm:"not null"`
	Description string
	Location    string
	Type        string
	Status      string `gorm:"index;not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

type SelectionStageModel struct {
	ID         string `gorm:"primaryKey;type:uuid"`
	JobID      string `gorm:"index;type:uuid;not null"`
	Name       string `gorm:"not null"`
	StageOrder int    `gorm:"not null"`
	CreatedAt  time.Time
}

type ApplicationModel struct {
	ID             string `gorm:"primaryKey;type:uuid"`
	JobID          string `gorm:"index;type:uuid;not null"`
	CandidateID    string `gorm:"index;type:uuid;not null"`
	Status         string `gorm:"index;not null"`
	CurrentStageID string `gorm:"type:uuid;not null"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type ApplicationStageHistoryModel struct {
	ID            string `gorm:"primaryKey;type:uuid"`
	ApplicationID string `gorm:"index;type:uuid;not null"`
	StageID       string `gorm:"type:uuid;not null"`
	Action        string `gorm:"not null"`
	Notes         string
	CreatedAt     time.Time
}

type RefreshTokenModel struct {
	ID        string `gorm:"primaryKey;type:uuid"`
	UserID    string `gorm:"index;type:uuid;not null"`
	ExpiresAt time.Time
	Revoked   bool `gorm:"index;not null"`
	CreatedAt time.Time
}

type PasswordResetTokenModel struct {
	ID        string `gorm:"primaryKey;type:uuid"`
	UserID    string `gorm:"index;type:uuid;not null"`
	Token     string `gorm:"uniqueIndex;not null"`
	ExpiresAt time.Time
	Used      bool `gorm:"index;not null"`
	CreatedAt time.Time
}
