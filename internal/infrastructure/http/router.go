package httpadapter

import (
	"net/http"
	"strings"

	"backend-hunting/internal/infrastructure/http/middleware"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

const APIPrefixV1 = "/api/v1"

func NewRouter(handler Handler, authMW middleware.AuthMiddleware) *gin.Engine {
	r := gin.Default()

	r.GET("/health", Health)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group(APIPrefixV1)

	anon := v1.Group("/")
	anon.Use(authMW.BlockIfAuthenticated())
	anon.POST("/auth/register", handler.Register)
	anon.POST("/auth/login", handler.Login)

	v1.POST("/auth/refresh", handler.Refresh)
	v1.POST("/auth/logout", handler.Logout)
	v1.POST("/auth/password/forgot", handler.ForgotPassword)
	v1.POST("/auth/password/reset", handler.ResetPassword)

	v1.GET("/jobs", handler.SearchJobs)
	v1.GET("/jobs/:id", handler.GetJob)

	protected := v1.Group("/")
	protected.Use(authMW.RequireAuth())
	protected.GET("/me", handler.Me)
	protected.GET("/me/jobs", authMW.RequireRole("recruiter"), handler.MyJobs)
	protected.GET("/me/applications", authMW.RequireRole("candidate"), handler.MyApplications)
	protected.GET("/jobs/:id/applications", authMW.RequireRole("recruiter"), handler.ListJobApplications)
	protected.POST("/jobs", authMW.RequireRole("recruiter"), handler.CreateJob)
	protected.PUT("/jobs/:id", authMW.RequireRole("recruiter"), handler.UpdateJob)
	protected.DELETE("/jobs/:id", authMW.RequireRole("recruiter"), handler.DeleteJob)
	protected.POST("/jobs/:id/applications", authMW.RequireRole("candidate"), handler.ApplyToJob)
	protected.POST("/applications/:id/stages/advance", authMW.RequireRole("recruiter"), handler.AdvanceStage)
	protected.POST("/applications/:id/stages/reject", authMW.RequireRole("recruiter"), handler.RejectApplication)

	return r
}

func ParseSameSite(v string) http.SameSite {
	switch strings.ToLower(v) {
	case "strict":
		return http.SameSiteStrictMode
	case "none":
		return http.SameSiteNoneMode
	default:
		return http.SameSiteLaxMode
	}
}
