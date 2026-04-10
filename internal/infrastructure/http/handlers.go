package httpadapter

import (
	"net/http"
	"time"

	domainjobs "backend-hunting/internal/domain/jobs"
	apicache "backend-hunting/internal/infrastructure/cache"
	"backend-hunting/internal/infrastructure/http/dto/input"
	"backend-hunting/internal/infrastructure/http/dto/output"
	"backend-hunting/internal/shared/response"
	"backend-hunting/internal/shared/validate"
	"backend-hunting/internal/usecases"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	Auth       usecases.AuthService
	Jobs       usecases.JobService
	Apps       usecases.ApplicationService
	Cache      *apicache.Store
	CookieConf CookieConfig
}

type CookieConfig struct {
	Domain   string
	Secure   bool
	SameSite http.SameSite
}

// @Summary Cadastro
// @Tags auth
// @Accept json
// @Produce json
// @Param request body input.RegisterRequest true "Dados de cadastro"
// @Success 201 {object} swagger.Envelope
// @Failure 400 {object} swagger.ErrorEnvelope
// @Failure 409 {object} swagger.ErrorEnvelope
// @Router /api/v1/auth/register [post]
func (h Handler) Register(c *gin.Context) {
	var req input.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "invalid payload")
		return
	}
	if err := h.Auth.Register(c.Request.Context(), req.Email, req.Password, req.Role); err != nil {
		response.Error(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, output.RegisterCreated{}.Data())
}

// @Summary Login
// @Tags auth
// @Accept json
// @Produce json
// @Param request body input.LoginRequest true "Credenciais"
// @Success 200 {object} swagger.Envelope
// @Failure 400 {object} swagger.ErrorEnvelope
// @Failure 401 {object} swagger.ErrorEnvelope
// @Router /api/v1/auth/login [post]
func (h Handler) Login(c *gin.Context) {
	var req input.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "invalid payload")
		return
	}
	tokens, err := h.Auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		response.Error(c, err)
		return
	}
	h.setRefreshCookie(c, tokens.RefreshToken)
	response.JSON(c, http.StatusOK, output.AccessToken{AccessToken: tokens.AccessToken}.Data())
}

// @Summary Refresh token
// @Tags auth
// @Produce json
// @Success 200 {object} swagger.Envelope
// @Failure 401 {object} swagger.ErrorEnvelope
// @Router /api/v1/auth/refresh [post]
func (h Handler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil || refreshToken == "" {
		response.Error(c, err)
		return
	}
	tokens, refreshErr := h.Auth.Refresh(c.Request.Context(), refreshToken)
	if refreshErr != nil {
		response.Error(c, refreshErr)
		return
	}
	h.setRefreshCookie(c, tokens.RefreshToken)
	response.JSON(c, http.StatusOK, output.AccessToken{AccessToken: tokens.AccessToken}.Data())
}

// @Summary Logout
// @Tags auth
// @Produce json
// @Success 200 {object} swagger.Envelope
// @Router /api/v1/auth/logout [post]
func (h Handler) Logout(c *gin.Context) {
	refreshToken, _ := c.Cookie("refresh_token")
	_ = h.Auth.Logout(c.Request.Context(), refreshToken)
	c.SetCookie("refresh_token", "", -1, "/", h.CookieConf.Domain, h.CookieConf.Secure, true)
	response.JSON(c, http.StatusOK, output.LoggedOut{}.Data())
}

// @Summary Esqueci a senha
// @Tags auth
// @Accept json
// @Produce json
// @Param request body input.ForgotPasswordRequest true "E-mail"
// @Success 200 {object} swagger.Envelope
// @Failure 400 {object} swagger.ErrorEnvelope
// @Router /api/v1/auth/password/forgot [post]
func (h Handler) ForgotPassword(c *gin.Context) {
	var req input.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "invalid payload")
		return
	}
	if err := h.Auth.ForgotPassword(c.Request.Context(), req.Email); err != nil {
		response.Error(c, err)
		return
	}
	response.JSON(c, http.StatusOK, output.PasswordResetSent{}.Data())
}

// @Summary Redefinir senha
// @Tags auth
// @Accept json
// @Produce json
// @Param request body input.ResetPasswordRequest true "Token e nova senha"
// @Success 200 {object} swagger.Envelope
// @Failure 400 {object} swagger.ErrorEnvelope
// @Failure 401 {object} swagger.ErrorEnvelope
// @Router /api/v1/auth/password/reset [post]
func (h Handler) ResetPassword(c *gin.Context) {
	var req input.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "invalid payload")
		return
	}
	if err := h.Auth.ResetPassword(c.Request.Context(), req.Token, req.NewPassword); err != nil {
		response.Error(c, err)
		return
	}
	response.JSON(c, http.StatusOK, output.PasswordResetOK{}.Data())
}

// @Summary Perfil atual
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} swagger.Envelope
// @Failure 401 {object} swagger.ErrorEnvelope
// @Failure 404 {object} swagger.ErrorEnvelope
// @Router /api/v1/me [get]
func (h Handler) Me(c *gin.Context) {
	userID := c.GetString("user_id")
	u, err := h.Auth.Me(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.JSON(c, http.StatusOK, output.NewUserMe(u).Data())
}

// @Summary Criar vaga
// @Tags jobs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body input.UpsertJobRequest true "Vaga"
// @Success 201 {object} swagger.Envelope
// @Failure 400 {object} swagger.ErrorEnvelope
// @Failure 401 {object} swagger.ErrorEnvelope
// @Failure 403 {object} swagger.ErrorEnvelope
// @Router /api/v1/jobs [post]
func (h Handler) CreateJob(c *gin.Context) {
	userID := c.GetString("user_id")
	var req input.UpsertJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "invalid payload")
		return
	}
	job, err := h.Jobs.Create(c.Request.Context(), usecases.CreateJobInput{
		RecruiterID: userID,
		Title:       req.Title,
		Description: req.Description,
		Location:    req.Location,
		Type:        req.Type,
		Status:      req.Status,
		Stages:      req.Stages,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	h.invalidateJob(c, job.ID, userID)
	response.JSON(c, http.StatusCreated, output.JobCreated{Job: job}.Data())
}

// @Summary Atualizar vaga
// @Tags jobs
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID da vaga"
// @Param request body input.UpsertJobRequest true "Vaga"
// @Success 200 {object} swagger.Envelope
// @Failure 400 {object} swagger.ErrorEnvelope
// @Failure 401 {object} swagger.ErrorEnvelope
// @Failure 403 {object} swagger.ErrorEnvelope
// @Failure 404 {object} swagger.ErrorEnvelope
// @Router /api/v1/jobs/{id} [put]
func (h Handler) UpdateJob(c *gin.Context) {
	userID := c.GetString("user_id")
	id := c.Param("id")
	if rejectInvalidResourceID(c, id) {
		return
	}
	var req input.UpsertJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "invalid payload")
		return
	}
	job, err := h.Jobs.Update(c.Request.Context(), id, userID, req.Title, req.Description, req.Location, req.Type, req.Status)
	if err != nil {
		response.Error(c, err)
		return
	}
	h.invalidateJob(c, job.ID, userID)
	response.JSON(c, http.StatusOK, output.JobUpdated{Job: job}.Data())
}

// @Summary Excluir vaga (lógico)
// @Tags jobs
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID da vaga"
// @Success 200 {object} swagger.Envelope
// @Failure 401 {object} swagger.ErrorEnvelope
// @Failure 403 {object} swagger.ErrorEnvelope
// @Failure 404 {object} swagger.ErrorEnvelope
// @Router /api/v1/jobs/{id} [delete]
func (h Handler) DeleteJob(c *gin.Context) {
	userID := c.GetString("user_id")
	jobID := c.Param("id")
	if rejectInvalidResourceID(c, jobID) {
		return
	}
	if err := h.Jobs.SoftDelete(c.Request.Context(), jobID, userID); err != nil {
		response.Error(c, err)
		return
	}
	h.invalidateJob(c, jobID, userID)
	response.JSON(c, http.StatusOK, output.JobSoftDeleted{}.Data())
}

// @Summary Buscar vagas
// @Tags jobs
// @Produce json
// @Param q query string false "Termo (título/descrição)"
// @Param location query string false "Local"
// @Param type query string false "Tipo"
// @Param status query string false "Status"
// @Success 200 {object} swagger.Envelope
// @Failure 400 {object} swagger.ErrorEnvelope
// @Router /api/v1/jobs [get]
func (h Handler) SearchJobs(c *gin.Context) {
	var q input.JobSearchQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.ValidationError(c, "invalid query")
		return
	}
	cacheKey := searchJobsCacheKey(c)
	if h.tryCache(c, cacheKey) {
		return
	}
	jobs, err := h.Jobs.Search(c.Request.Context(), domainjobs.JobFilters{
		Search:   q.Q,
		Location: q.Location,
		Type:     q.Type,
		Status:   q.Status,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	data := output.JobsList{Jobs: jobs}.Data()
	h.putCache(c, cacheKey, data)
	response.JSON(c, http.StatusOK, data)
}

// @Summary Obter vaga
// @Tags jobs
// @Produce json
// @Param id path string true "ID da vaga"
// @Success 200 {object} swagger.Envelope
// @Failure 404 {object} swagger.ErrorEnvelope
// @Router /api/v1/jobs/{id} [get]
func (h Handler) GetJob(c *gin.Context) {
	id := c.Param("id")
	if rejectInvalidResourceID(c, id) {
		return
	}
	key := apicache.JobByIDCacheKey(id)
	if h.tryCache(c, key) {
		return
	}
	job, err := h.Jobs.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	data := output.JobOne{Job: job}.Data()
	h.putCache(c, key, data)
	response.JSON(c, http.StatusOK, data)
}

// @Summary Minhas vagas
// @Tags jobs
// @Produce json
// @Security BearerAuth
// @Success 200 {object} swagger.Envelope
// @Failure 401 {object} swagger.ErrorEnvelope
// @Failure 403 {object} swagger.ErrorEnvelope
// @Router /api/v1/me/jobs [get]
func (h Handler) MyJobs(c *gin.Context) {
	userID := c.GetString("user_id")
	key := apicache.MeJobsCacheKey(userID)
	if h.tryCache(c, key) {
		return
	}
	jobs, err := h.Jobs.ListByRecruiter(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	data := output.JobsList{Jobs: jobs}.Data()
	h.putCache(c, key, data)
	response.JSON(c, http.StatusOK, data)
}

// @Summary Candidatar-se
// @Tags applications
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID da vaga"
// @Success 201 {object} swagger.Envelope
// @Failure 401 {object} swagger.ErrorEnvelope
// @Failure 403 {object} swagger.ErrorEnvelope
// @Failure 404 {object} swagger.ErrorEnvelope
// @Failure 409 {object} swagger.ErrorEnvelope
// @Router /api/v1/jobs/{id}/applications [post]
func (h Handler) ApplyToJob(c *gin.Context) {
	userID := c.GetString("user_id")
	jobID := c.Param("id")
	if rejectInvalidResourceID(c, jobID) {
		return
	}
	jobRef, _ := h.Jobs.GetByID(c.Request.Context(), jobID)
	app, err := h.Apps.ApplyToJob(c.Request.Context(), userID, jobID)
	if err != nil {
		response.Error(c, err)
		return
	}
	if jobRef != nil {
		h.invalidateJob(c, jobRef.ID, jobRef.RecruiterID)
	}
	h.invalidateCandidateApplications(c, userID)
	response.JSON(c, http.StatusCreated, output.ApplicationCreated{Application: app}.Data())
}

// @Summary Minhas candidaturas
// @Tags applications
// @Produce json
// @Security BearerAuth
// @Success 200 {object} swagger.Envelope
// @Failure 401 {object} swagger.ErrorEnvelope
// @Failure 403 {object} swagger.ErrorEnvelope
// @Router /api/v1/me/applications [get]
func (h Handler) MyApplications(c *gin.Context) {
	userID := c.GetString("user_id")
	key := apicache.MeApplicationsCacheKey(userID)
	if h.tryCache(c, key) {
		return
	}
	apps, err := h.Apps.ListMyApplications(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	data := output.ApplicationsList{Applications: apps}.Data()
	h.putCache(c, key, data)
	response.JSON(c, http.StatusOK, data)
}

// @Summary Candidaturas por vaga
// @Tags applications
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID da vaga"
// @Success 200 {object} swagger.Envelope
// @Failure 401 {object} swagger.ErrorEnvelope
// @Failure 403 {object} swagger.ErrorEnvelope
// @Failure 404 {object} swagger.ErrorEnvelope
// @Router /api/v1/jobs/{id}/applications [get]
func (h Handler) ListJobApplications(c *gin.Context) {
	jobID := c.Param("id")
	if rejectInvalidResourceID(c, jobID) {
		return
	}
	userID := c.GetString("user_id")
	key := apicache.JobApplicationsCacheKey(jobID)
	if h.tryCache(c, key) {
		return
	}
	apps, err := h.Apps.ListApplicationsForJob(c.Request.Context(), jobID, userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	items := make([]gin.H, 0, len(apps))
	for _, app := range apps {
		cand, _ := h.Auth.UserByID(c.Request.Context(), app.CandidateID)
		email := ""
		if cand != nil {
			email = cand.Email
		}
		stage := h.Apps.StageNameByID(c.Request.Context(), app.CurrentStageID)
		items = append(items, gin.H{
			"id":               app.ID,
			"job_id":           app.JobID,
			"candidate_id":     app.CandidateID,
			"status":           string(app.Status),
			"current_stage_id": app.CurrentStageID,
			"stage":            stage,
			"candidate":        gin.H{"email": email},
		})
	}
	data := gin.H{"applications": items}
	h.putCache(c, key, data)
	response.JSON(c, http.StatusOK, data)
}

// @Summary Avançar etapa
// @Tags applications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID da candidatura"
// @Param request body input.StageActionRequest false "Notas opcionais"
// @Success 200 {object} swagger.Envelope
// @Failure 400 {object} swagger.ErrorEnvelope
// @Failure 401 {object} swagger.ErrorEnvelope
// @Failure 403 {object} swagger.ErrorEnvelope
// @Failure 404 {object} swagger.ErrorEnvelope
// @Router /api/v1/applications/{id}/stages/advance [post]
func (h Handler) AdvanceStage(c *gin.Context) {
	var req input.StageActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "invalid payload")
		return
	}
	appID := c.Param("id")
	if rejectInvalidResourceID(c, appID) {
		return
	}
	if err := h.Apps.AdvanceStage(c.Request.Context(), appID, c.GetString("user_id"), req.Notes); err != nil {
		response.Error(c, err)
		return
	}
	if app, _ := h.Apps.GetByID(c.Request.Context(), appID); app != nil {
		h.invalidateCandidateApplications(c, app.CandidateID)
	}
	response.JSON(c, http.StatusOK, output.StageAdvanced{}.Data())
}

// @Summary Reprovar candidatura
// @Tags applications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "ID da candidatura"
// @Param request body input.StageActionRequest false "Notas opcionais"
// @Success 200 {object} swagger.Envelope
// @Failure 400 {object} swagger.ErrorEnvelope
// @Failure 401 {object} swagger.ErrorEnvelope
// @Failure 403 {object} swagger.ErrorEnvelope
// @Failure 404 {object} swagger.ErrorEnvelope
// @Router /api/v1/applications/{id}/stages/reject [post]
func (h Handler) RejectApplication(c *gin.Context) {
	var req input.StageActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, "invalid payload")
		return
	}
	appID := c.Param("id")
	if rejectInvalidResourceID(c, appID) {
		return
	}
	if err := h.Apps.Reject(c.Request.Context(), appID, c.GetString("user_id"), req.Notes); err != nil {
		response.Error(c, err)
		return
	}
	if app, _ := h.Apps.GetByID(c.Request.Context(), appID); app != nil {
		h.invalidateCandidateApplications(c, app.CandidateID)
	}
	response.JSON(c, http.StatusOK, output.ApplicationRejected{}.Data())
}

func rejectInvalidResourceID(c *gin.Context, id string) bool {
	if validate.ResourceID(id) {
		return false
	}
	response.ValidationError(c, "invalid id")
	return true
}

func (h Handler) setRefreshCookie(c *gin.Context, refreshToken string) {
	maxAge := int((7 * 24 * time.Hour).Seconds())
	c.SetSameSite(h.CookieConf.SameSite)
	c.SetCookie("refresh_token", refreshToken, maxAge, "/", h.CookieConf.Domain, h.CookieConf.Secure, true)
}
