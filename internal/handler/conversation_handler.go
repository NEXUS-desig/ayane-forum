package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"forum/internal/middleware"
	"forum/internal/service"
	apperr "forum/pkg/errors"
)

type ConversationHandler struct {
	svc service.ConversationService
}

func NewConversationHandler(svc service.ConversationService) *ConversationHandler {
	return &ConversationHandler{svc: svc}
}

type getOrCreateConvReq struct {
	PeerID uint64 `json:"peer_id" binding:"required"`
}

// GetOrCreate 获取或创建与指定用户的会话
func (h *ConversationHandler) GetOrCreate(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	var req getOrCreateConvReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	conv, err := h.svc.GetOrCreateConversation(c.Request.Context(), userID, req.PeerID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": conv})
}

type sendMessageReq struct {
	Content string `json:"content" binding:"required,max=5000"`
}

// SendMessage 在指定会话中发送消息
func (h *ConversationHandler) SendMessage(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	var req sendMessageReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	msg, err := h.svc.SendMessage(c.Request.Context(), userID, id, req.Content)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": msg})
}

type sendMessageToUserReq struct {
	ReceiverID uint64 `json:"receiver_id" binding:"required"`
	Content    string `json:"content" binding:"required,max=5000"`
}

// SendMessageToUser 给指定用户发送消息（自动创建会话）
func (h *ConversationHandler) SendMessageToUser(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	var req sendMessageToUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	msg, err := h.svc.SendMessageToUser(c.Request.Context(), userID, req.ReceiverID, req.Content)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": msg})
}

// List 列出当前用户参与的所有会话
func (h *ConversationHandler) List(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, total, err := h.svc.ListConversations(c.Request.Context(), userID, page, size)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": list, "total": total}})
}

// ListMessages 列出会话消息（首次拉取自动标记已读）
func (h *ConversationHandler) ListMessages(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "50"))
	list, total, err := h.svc.ListMessages(c.Request.Context(), userID, id, page, size)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": list, "total": total}})
}

// RecallMessage 撤回自己的私信消息（2 分钟内）
func (h *ConversationHandler) RecallMessage(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	msgID, err := strconv.ParseUint(c.Param("msg_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid msg_id"})
		return
	}
	if err := h.svc.RecallMessage(c.Request.Context(), userID, msgID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// MarkRead 标记会话中对方发的消息为已读
func (h *ConversationHandler) MarkRead(c *gin.Context) {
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

// GetUnread 返回当前用户各会话未读数 map[conversationID]int
func (h *ConversationHandler) GetUnread(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	m, err := h.svc.GetUnreadCounts(c.Request.Context(), userID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": m})
}

// SyncUnread 从 MySQL 重算未读数并覆盖 Redis，登录后调用
func (h *ConversationHandler) SyncUnread(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	if err := h.svc.SyncUnreadFromDB(c.Request.Context(), userID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// Heartbeat 更新当前用户在线心跳
func (h *ConversationHandler) Heartbeat(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	if err := h.svc.Heartbeat(c.Request.Context(), userID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// IsOnline 查询指定用户是否在线
func (h *ConversationHandler) IsOnline(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("user_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid user_id"})
		return
	}
	online, err := h.svc.IsOnline(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"user_id": id, "online": online}})
}
