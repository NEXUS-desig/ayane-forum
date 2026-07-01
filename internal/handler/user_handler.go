package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"forum/internal/middleware"
	"forum/internal/repository"
	"forum/internal/service"
	apperr "forum/pkg/errors"
)

// UserHandler 用户资料相关 HTTP 处理器
type UserHandler struct {
	userSvc   service.UserService
	onlineSvc repository.OnlineRepository
}

// NewUserHandler 创建用户处理器，onlineSvc 用于查询在线状态
func NewUserHandler(userSvc service.UserService, onlineSvc repository.OnlineRepository) *UserHandler {
	return &UserHandler{userSvc: userSvc, onlineSvc: onlineSvc}
}

type updateProfileReq struct {
	Nickname    string `json:"nickname" binding:"required,max=50"`
	AvatarColor string `json:"avatar_color" binding:"max=7"`
	Signature   string `json:"signature" binding:"max=200"`
}

// UpdateProfile 修改用户资料
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	var req updateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	if err := h.userSvc.UpdateProfile(c.Request.Context(), userID, req.Nickname, req.AvatarColor, req.Signature); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

type changePasswordReq struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// ChangePassword 修改密码
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	var req changePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	if err := h.userSvc.ChangePassword(c.Request.Context(), userID, req.OldPassword, req.NewPassword); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// GetProfile 获取当前登录用户资料
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	user, err := h.userSvc.GetProfile(c.Request.Context(), userID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": user})
}

type updateRoleReq struct {
	UserID uint64 `json:"user_id" binding:"required"`
	Role   int8   `json:"role" binding:"oneof=0 1 2"`
}

// UpdateRole 管理员修改用户角色
func (h *UserHandler) UpdateRole(c *gin.Context) {
	operatorID := c.GetUint64(middleware.ContextUserID)
	var req updateRoleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	if err := h.userSvc.UpdateRole(c.Request.Context(), operatorID, req.UserID, req.Role); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// Online 查询指定用户是否在线（基于 Redis online:{user_id} 心跳）
func (h *UserHandler) Online(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	online, err := h.onlineSvc.IsOnline(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"online": online}})
}
