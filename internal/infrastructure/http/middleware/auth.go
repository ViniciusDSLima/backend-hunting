package middleware

import (
	"strings"

	domainauth "backend-hunting/internal/domain/auth"
	"backend-hunting/internal/shared/apperror"
	"backend-hunting/internal/shared/response"
	"github.com/gin-gonic/gin"
)

const (
	ContextUserIDKey = "user_id"
	ContextRoleKey   = "role"
)

type AuthMiddleware struct {
	Tokens domainauth.TokenManager
}

func (m AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := bearer(c.GetHeader("Authorization"))
		if token == "" {
			response.Error(c, apperror.ErrUnauthorized)
			c.Abort()
			return
		}

		claims, err := m.Tokens.ParseAccessToken(token)
		if err != nil {
			response.Error(c, apperror.ErrUnauthorized)
			c.Abort()
			return
		}

		c.Set(ContextUserIDKey, claims.UserID)
		c.Set(ContextRoleKey, claims.Role)
		c.Next()
	}
}

func (m AuthMiddleware) RequireRole(allowed ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleRaw, exists := c.Get(ContextRoleKey)
		if !exists {
			response.Error(c, apperror.ErrUnauthorized)
			c.Abort()
			return
		}
		role, ok := roleRaw.(string)
		if !ok {
			response.Error(c, apperror.ErrUnauthorized)
			c.Abort()
			return
		}

		for _, a := range allowed {
			if role == a {
				c.Next()
				return
			}
		}

		response.Error(c, apperror.ErrForbidden)
		c.Abort()
	}
}

func (m AuthMiddleware) BlockIfAuthenticated() gin.HandlerFunc {
	return func(c *gin.Context) {
		if token := bearer(c.GetHeader("Authorization")); token != "" {
			if _, err := m.Tokens.ParseAccessToken(token); err == nil {
				response.Error(c, apperror.ErrConflict)
				c.Abort()
				return
			}
		}

		if refreshCookie, err := c.Cookie("refresh_token"); err == nil && refreshCookie != "" {
			if _, parseErr := m.Tokens.ParseRefreshToken(refreshCookie); parseErr == nil {
				response.Error(c, apperror.ErrConflict)
				c.Abort()
				return
			}
		}
		c.Next()
	}
}

func bearer(header string) string {
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
