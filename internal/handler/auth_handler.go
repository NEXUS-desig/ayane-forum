package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"forum/internal/middleware"
	"forum/internal/repository"
	"forum/internal/service"
	"forum/pkg/captcha"
	apperr "forum/pkg/errors"
)

// AuthHandler 认证相关 HTTP 处理器
type AuthHandler struct {
	authSvc    service.AuthService
	sessionSvc repository.SessionRepository
	captchaMgr *captcha.Manager
}

// NewAuthHandler 创建认证处理器，sessionSvc 用于登出时将 token 加入黑名单，
// captchaMgr 用于注册/登录/发送验证码的人机验证。
func NewAuthHandler(authSvc service.AuthService, sessionSvc repository.SessionRepository, captchaMgr *captcha.Manager) *AuthHandler {
	return &AuthHandler{authSvc: authSvc, sessionSvc: sessionSvc, captchaMgr: captchaMgr}
}

type registerReq struct {
	Username    string `json:"username" binding:"required,min=3,max=50"`
	Password    string `json:"password" binding:"required,min=6,max=50"`
	Nickname    string `json:"nickname" binding:"max=50"`
	CaptchaID   string `json:"captcha_id" binding:"required"`
	CaptchaCode string `json:"captcha_code" binding:"required"`
}

// Register 注册新用户
func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	if err := verifyCaptcha(h.captchaMgr, req.CaptchaID, req.CaptchaCode); err != nil {
		writeError(c, err)
		return
	}
	user, err := h.authSvc.Register(c.Request.Context(), req.Username, req.Password, req.Nickname)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": user})
}

type sendCodeReq struct {
	Email       string `json:"email" binding:"required,email"`
	CaptchaID   string `json:"captcha_id" binding:"required"`
	CaptchaCode string `json:"captcha_code" binding:"required"`
}

// SendCode 发送邮箱验证码
func (h *AuthHandler) SendCode(c *gin.Context) {
	var req sendCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	if err := verifyCaptcha(h.captchaMgr, req.CaptchaID, req.CaptchaCode); err != nil {
		writeError(c, err)
		return
	}
	if err := h.authSvc.SendCode(c.Request.Context(), req.Email); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

type registerByEmailReq struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6,max=50"`
	Code     string `json:"code" binding:"required,len=6"`
	Nickname string `json:"nickname" binding:"max=50"`
}

// RegisterByEmail 邮箱验证码注册。
// 注意：此接口不要求图形验证码，因为邮箱验证码本身已是强人机验证（需收邮件才能获取）。
// 图形验证码仅在 SendCode（发送邮箱验证码）环节强制，防止邮件轰炸。
func (h *AuthHandler) RegisterByEmail(c *gin.Context) {
	var req registerByEmailReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	user, err := h.authSvc.RegisterByEmail(c.Request.Context(), req.Username, req.Email, req.Password, req.Nickname, req.Code)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": user})
}

type loginReq struct {
	Username    string `json:"username" binding:"required,max=50"`
	Password    string `json:"password" binding:"required,max=72"`
	CaptchaID   string `json:"captcha_id" binding:"required,max=64"`
	CaptchaCode string `json:"captcha_code" binding:"required,max=16"`
}

// Login 用户登录，返回 JWT token
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	if err := verifyCaptcha(h.captchaMgr, req.CaptchaID, req.CaptchaCode); err != nil {
		writeError(c, err)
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
