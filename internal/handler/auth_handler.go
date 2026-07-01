package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"forum/internal/middleware"
	"forum/internal/repository"
	"forum/internal/service"
	apperr "forum/pkg/errors"
)

// AuthHandler 认证相关 HTTP 处理器
type AuthHandler struct {
	authSvc    service.AuthService
	sessionSvc repository.SessionRepository
}

// NewAuthHandler 创建认证处理器，sessionSvc 用于登出时将 token 加入黑名单
func NewAuthHandler(authSvc service.AuthService, sessionSvc repository.SessionRepository) *AuthHandler {
	return &AuthHandler{authSvc: authSvc, sessionSvc: sessionSvc}
}

type registerReq struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6,max=50"`
	Nickname string `json:"nickname" binding:"max=50"`
}

// Register 注册新用户
func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	user, err := h.authSvc.Register(c.Request.Context(), req.Username, req.Password, req.Nickname)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": user})
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Login 用户登录，返回 JWT token
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	token, user, err := h.authSvc.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "msg": "ok",
		"data": gin.H{"token": token, "user": user},
	})
}

// Logout 登出：把当前 token 加入黑名单，TTL = token 剩余有效期
func (h *AuthHandler) Logout(c *gin.Context) {
	tokenStr, _ := c.Get(middleware.ContextToken)
	token, _ := tokenStr.(string)
	if token == "" {
		c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
		return
	}
	var ttl time.Duration
	if exp, ok := c.Get(middleware.ContextTokenExp); ok {
		if t, ok2 := exp.(time.Time); ok2 {
			ttl = time.Until(t)
		}
	}
	if ttl > 0 {
		if err := h.sessionSvc.Blacklist(c.Request.Context(), token, ttl); err != nil {
			writeError(c, err)
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// writeError 统一翻译 service 层错误为 HTTP 响应
func writeError(c *gin.Context, err error) {
	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.HTTP, gin.H{"code": appErr.Code, "msg": appErr.Msg})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"code": apperr.ErrInternal.Code, "msg": apperr.ErrInternal.Msg})
}
