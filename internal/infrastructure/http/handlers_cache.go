package httpadapter

import (
	"net/http"

	apicache "backend-hunting/internal/infrastructure/cache"
	"backend-hunting/internal/shared/response"
	"github.com/gin-gonic/gin"
)

func (h Handler) tryCache(c *gin.Context, key string) bool {
	if h.Cache == nil || !h.Cache.Enabled() {
		return false
	}
	data, ok := h.Cache.GetData(c.Request.Context(), key)
	if !ok {
		return false
	}
	response.JSON(c, http.StatusOK, data)
	return true
}

func (h Handler) putCache(c *gin.Context, key string, data gin.H) {
	if h.Cache == nil || !h.Cache.Enabled() {
		return
	}
	_ = h.Cache.SetData(c.Request.Context(), key, data)
}

func (h Handler) invalidateJob(c *gin.Context, jobID, recruiterID string) {
	if h.Cache == nil || !h.Cache.Enabled() {
		return
	}
	h.Cache.InvalidateJob(c.Request.Context(), jobID, recruiterID)
}

func (h Handler) invalidateCandidateApplications(c *gin.Context, candidateID string) {
	if h.Cache == nil || !h.Cache.Enabled() {
		return
	}
	h.Cache.InvalidateCandidateApplications(c.Request.Context(), candidateID)
}

func searchJobsCacheKey(c *gin.Context) string {
	return apicache.JobsSearchCacheKey(c.Request.URL.RawQuery)
}
