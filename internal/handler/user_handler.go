package handler

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"forum/internal/middleware"
	"forum/internal/repository"
	"forum/internal/service"
	apperr "forum/pkg/errors"
)

// UserHandler 用户资料相关 HTTP 处理器
type UserHandler struct {
	userSvc       service.UserService
	onlineSvc     repository.OnlineRepository
	uploadDir     string
	maxUploadSize int64
}

// NewUserHandler 创建用户处理器，onlineSvc 用于查询在线状态
func NewUserHandler(userSvc service.UserService, onlineSvc repository.OnlineRepository, uploadDir string, maxUploadSize int64) *UserHandler {
	if maxUploadSize <= 0 {
		maxUploadSize = 5 << 20
	}
	return &UserHandler{
		userSvc:       userSvc,
		onlineSvc:     onlineSvc,
		uploadDir:     uploadDir,
		maxUploadSize: maxUploadSize,
	}
}

type updateProfileReq struct {
	Nickname    string  `json:"nickname" binding:"required,max=50"`
	AvatarColor *string `json:"avatar_color" binding:"omitempty,max=7"`
	Signature   *string `json:"signature" binding:"omitempty,max=200"`
}

// UpdateProfile 修改用户资料，返回更新后的用户信息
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
	user, err := h.userSvc.GetProfile(c.Request.Context(), userID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": user})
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

// UploadAvatar 上传头像。接受 multipart/form-data 字段 file，保存为 uploads/avatars/{userID}.{ext}。
func (h *UserHandler) UploadAvatar(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "请选择要上传的图片"})
		return
	}
	// 检查文件大小（上限由 config.yaml 的 upload.max_size 控制）
	if file.Size > h.maxUploadSize {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "图片大小超过上限"})
		return
	}
	// 检查文件类型
	ext := ""
	switch file.Header.Get("Content-Type") {
	case "image/jpeg", "image/jpg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/gif":
		ext = ".gif"
	case "image/webp":
		ext = ".webp"
	default:
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "仅支持 jpg/png/gif/webp 格式"})
		return
	}
	// 保存文件：uploads/avatars/{userID}_{timestamp}.{ext}
	// 加时间戳避免浏览器/CDN 缓存旧头像
	filename := fmt.Sprintf("%d_%d%s", userID, time.Now().Unix(), ext)
	savePath := filepath.Join(h.uploadDir, "avatars", filename)
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": apperr.ErrInternal.Code, "msg": "保存头像失败"})
		return
	}
	// 更新数据库 avatar 字段为可访问 URL
	avatarURL := fmt.Sprintf("/uploads/avatars/%s", filename)
	if err := h.userSvc.UploadAvatar(c.Request.Context(), userID, avatarURL); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"avatar": avatarURL}})
}

// ListAvatars 返回当前用户的历史头像列表
func (h *UserHandler) ListAvatars(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	list, err := h.userSvc.ListAvatars(c.Request.Context(), userID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": list, "total": len(list)}})
}

// UseAvatar 选择某条历史头像作为当前头像
func (h *UserHandler) UseAvatar(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	avatarID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	if err := h.userSvc.UseAvatar(c.Request.Context(), userID, avatarID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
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
