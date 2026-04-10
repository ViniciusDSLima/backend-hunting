package httpadapter

import (
	"net/http"

	"backend-hunting/internal/infrastructure/swagger"
	"github.com/gin-gonic/gin"
)

// @Summary Health check
// @Description Endpoint simples para liveness/readiness (fora de /api/v1).
// @Tags system
// @Produce json
// @Success 200 {object} swagger.HealthResponse
// @Router /health [get]
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, swagger.HealthResponse{Status: "ok"})
}
