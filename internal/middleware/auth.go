package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"forum/pkg/auth"
	apperr "forum/pkg/errors"
)

// context 键名常量
const (
	ContextUserID = "user_id"
	ContextRole   = "role"
)

// Auth 校验 JWT，将 user_id 和 role 写入 context
func Auth(issuer *auth.JWTIssuer) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractToken(c)
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": apperr.ErrUnauthorized.Code, "msg": apperr.ErrUnauthorized.Msg})
			return
		}
		claims, err := issuer.Verify(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": apperr.ErrUnauthorized.Code, "msg": apperr.ErrUnauthorized.Msg})
			return
		}
		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextRole, claims.Role)
		c.Next()
	}
}

// RequireRole 要求角色不低于指定级别
func RequireRole(minRole int8) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get(ContextRole)
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": apperr.ErrUnauthorized.Code, "msg": apperr.ErrUnauthorized.Msg})
			return
		}
		if role.(int8) < minRole {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": apperr.ErrForbidden.Code, "msg": apperr.ErrForbidden.Msg})
			return
		}
		c.Next()
	}
}

// extractToken 从 Authorization 头解析 Bearer token
func extractToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return ""
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return strings.TrimSpace(parts[1])
	}
	return authHeader
}
