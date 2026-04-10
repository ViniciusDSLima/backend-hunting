package database

import (
	gormadapter "backend-hunting/internal/infrastructure/persistence/gorm"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(dbURL string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dbURL), &gorm.Config{})
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&gormadapter.UserModel{},
		&gormadapter.JobModel{},
		&gormadapter.SelectionStageModel{},
		&gormadapter.ApplicationModel{},
		&gormadapter.ApplicationStageHistoryModel{},
		&gormadapter.RefreshTokenModel{},
		&gormadapter.PasswordResetTokenModel{},
	)
}
