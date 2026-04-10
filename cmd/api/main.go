// @title Backend Hunting API
// @version 1.0
// @description API de recrutamento e seleção: autenticação JWT (access + refresh via cookie httpOnly), vagas, candidaturas e etapas do processo.
// @termsOfService http://swagger.io/terms/

// @contact.name Suporte
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Envie no formato: Bearer {access_token}

package main

import (
	"log"

	_ "backend-hunting/docs"

	apicache "backend-hunting/internal/infrastructure/cache"
	consoleemail "backend-hunting/internal/infrastructure/email/console"
	httpadapter "backend-hunting/internal/infrastructure/http"
	"backend-hunting/internal/infrastructure/http/middleware"
	gormadapter "backend-hunting/internal/infrastructure/persistence/gorm"
	"backend-hunting/internal/shared/config"
	"backend-hunting/internal/shared/database"
	"backend-hunting/internal/shared/security"
	"backend-hunting/internal/usecases"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DBURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("migration failed: %v", err)
	}

	cacheStore, err := apicache.NewStore(cfg.RedisURL, cfg.CacheTTL)
	if err != nil {
		log.Fatalf("redis cache init failed: %v", err)
	}

	userRepo := gormadapter.NewUserRepository(db)
	jobRepo := gormadapter.NewJobRepository(db)
	stageRepo := gormadapter.NewStageRepository(db)
	appRepo := gormadapter.NewApplicationRepository(db)
	refreshRepo := gormadapter.NewRefreshTokenRepository(db)
	resetRepo := gormadapter.NewPasswordResetTokenRepository(db)
	uow := gormadapter.NewUnitOfWork(db)

	hasher := security.PasswordHasher{}
	jwtManager := usecases.TokenManagerAdapter{JWT: security.NewJWTManager(cfg.JWTSecret)}

	authService := usecases.AuthService{
		Users:                 userRepo,
		RefreshTokens:         refreshRepo,
		PasswordResetTokens:   resetRepo,
		Hasher:                hasher,
		Tokens:                jwtManager,
		EmailSender:           consoleemail.Sender{},
		Uow:                   uow,
		AccessDuration:        cfg.AccessTokenDuration,
		RefreshDuration:       cfg.RefreshTokenDuration,
		PasswordResetDuration: cfg.PasswordResetDuration,
	}

	jobService := usecases.JobService{
		Jobs:   jobRepo,
		Stages: stageRepo,
	}

	applicationService := usecases.ApplicationService{
		Applications: appRepo,
		Jobs:         jobRepo,
		Stages:       stageRepo,
		Uow:          uow,
	}

	handler := httpadapter.Handler{
		Auth:  authService,
		Jobs:  jobService,
		Apps:  applicationService,
		Cache: cacheStore,
		CookieConf: httpadapter.CookieConfig{
			Domain:   cfg.RefreshCookieDomain,
			Secure:   cfg.RefreshCookieSecure,
			SameSite: httpadapter.ParseSameSite(cfg.RefreshCookieSameSite),
		},
	}
	authMW := middleware.AuthMiddleware{Tokens: jwtManager}

	router := httpadapter.NewRouter(handler, authMW)
	log.Printf("backend-hunting API started on :%s\n", cfg.HTTPPort)
	if err := router.Run(":" + cfg.HTTPPort); err != nil {
		log.Fatalf("http server failed: %v", err)
	}
}
