package response

import (
	"net/http"

	"backend-hunting/internal/shared/apperror"
	"github.com/gin-gonic/gin"
)

func JSON(c *gin.Context, status int, data gin.H) {
	c.JSON(status, gin.H{
		"data":  data,
		"error": nil,
	})
}

func Error(c *gin.Context, err error) {
	appErr, ok := err.(*apperror.AppError)
	if !ok {
		appErr = apperror.ErrInternal
	}

	c.JSON(appErr.StatusCode, gin.H{
		"data": nil,
		"error": gin.H{
			"code":    appErr.Code,
			"message": appErr.Message,
		},
	})
}

func ValidationError(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, gin.H{
		"data": nil,
		"error": gin.H{
			"code":    "validation_error",
			"message": message,
		},
	})
}
