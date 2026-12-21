package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"forum/internal/model"
	"forum/internal/repository"
	"forum/pkg/auth"
	apperr "forum/pkg/errors"
)

// UserLookup 是鉴权只需要的最小用户查询能力（便于属性测试替换）。
type UserLookup interface {
	GetByID(ctx context.Context, id uint64) (*model.User, error)
}

// context 键名常量
const (
	ContextUserID   = "user_id"
	ContextRole     = "role"
	ContextToken    = "token"
	ContextTokenExp = "token_expires_at"
)

// 以下两个 key 类型用于把 userID / client_ip 写入 request context.Context，
// 供 service 层通过 middleware.UserID / middleware.ClientIP 读取。
type clientIPKey struct{}
type userIDKey struct{}

// WithClientIP 将客户端 IP 写入 context
func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, clientIPKey{}, ip)
}

// ClientIP 从 context 读取客户端 IP
func ClientIP(ctx context.Context) string {
	if v, ok := ctx.Value(clientIPKey{}).(string); ok {
		return v
	}
	return ""
}

// WithUserID 将操作者 userID 写入 context
func WithUserID(ctx context.Context, id uint64) context.Context {
	return context.WithValue(ctx, userIDKey{}, id)
}

// UserID 从 context 读取操作者 userID（用于版块等无 userID 参数的 service 方法）
func UserID(ctx context.Context) uint64 {
	if v, ok := ctx.Value(userIDKey{}).(uint64); ok {
		return v
	}
	return 0
}

// Auth 校验 JWT，检查黑名单，并以数据库中的当前用户角色为准（角色变更/降级立即生效），
// 然后把 user_id / role / token / 过期时间写入 gin.Context，把 userID 与 IP 注入 request context。
func Auth(issuer *auth.JWTIssuer, sessionRepo repository.SessionRepository, userRepo UserLookup) gin.HandlerFunc {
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
		// 检查 JWT 黑名单（登出失效）
		if sessionRepo != nil {
			black, err := sessionRepo.IsBlacklisted(c.Request.Context(), token)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": apperr.ErrInternal.Code, "msg": apperr.ErrInternal.Msg})
				return
			}
			if black {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": apperr.ErrUnauthorized.Code, "msg": "登录已失效，请重新登录"})
				return
			}
			// 令牌版本校验：修改密码后版本号递增，此前签发的 token 立即失效
			ver, err := sessionRepo.TokenVersion(c.Request.Context(), claims.UserID)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": apperr.ErrInternal.Code, "msg": apperr.ErrInternal.Msg})
				return
			}
			if claims.TokenVersion < ver {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": apperr.ErrUnauthorized.Code, "msg": "登录已失效，请重新登录"})
				return
			}
		}

		userID, role := claims.UserID, claims.Role
		if userRepo != nil {
			user, err := userRepo.GetByID(c.Request.Context(), claims.UserID)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": apperr.ErrInternal.Code, "msg": apperr.ErrInternal.Msg})
				return
			}
			if user == nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": apperr.ErrUnauthorized.Code, "msg": apperr.ErrUnauthorized.Msg})
				return
			}
			userID, role = user.ID, user.Role
		}

		// 注入 gin.Context 上下文值
		c.Set(ContextUserID, userID)
		c.Set(ContextRole, role)
		c.Set(ContextToken, token)
		if claims.ExpiresAt != nil {
			c.Set(ContextTokenExp, claims.ExpiresAt.Time)
		}
		// 注入 request context.Context，供 service 层读取 userID / IP
		ctx := WithUserID(c.Request.Context(), userID)
		ctx = WithClientIP(ctx, c.ClientIP())
		c.Request = c.Request.WithContext(ctx)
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
		r, ok := role.(int8)
		if !ok || r < minRole {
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
