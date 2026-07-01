package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"forum/internal/middleware"
	"forum/internal/service"
	apperr "forum/pkg/errors"
)

type NotificationHandler struct {
	svc service.NotificationService
}

func NewNotificationHandler(svc service.NotificationService) *NotificationHandler {
	return &NotificationHandler{svc: svc}
}

// ListUnread 获取当前用户未读通知列表（分页）
func (h *NotificationHandler) ListUnread(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, total, err := h.svc.GetUnreadList(c.Request.Context(), userID, page, size)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": list, "total": total}})
}

// UnreadCount 获取当前用户未读通知数
func (h *NotificationHandler) UnreadCount(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	count, err := h.svc.GetUnreadCount(c.Request.Context(), userID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"count": count}})
}

// MarkRead 标记单条通知已读
func (h *NotificationHandler) MarkRead(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	if err := h.svc.MarkRead(c.Request.Context(), userID, id); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// MarkAllRead 标记当前用户所有未读通知为已读
func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	if err := h.svc.MarkAllRead(c.Request.Context(), userID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}
