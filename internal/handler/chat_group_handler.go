package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"forum/internal/middleware"
	"forum/internal/service"
	apperr "forum/pkg/errors"
)

type ChatGroupHandler struct {
	svc service.ChatGroupService
}

func NewChatGroupHandler(svc service.ChatGroupService) *ChatGroupHandler {
	return &ChatGroupHandler{svc: svc}
}

type createGroupReq struct {
	Name        string  `json:"name" binding:"required,max=50"`
	AvatarColor string  `json:"avatar_color" binding:"required,len=7"`
	Description *string `json:"description" binding:"omitempty,max=200"`
}

func (h *ChatGroupHandler) CreateGroup(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	var req createGroupReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	g, err := h.svc.CreateGroup(c.Request.Context(), userID, req.Name, req.AvatarColor, req.Description)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": g})
}

type updateGroupReq struct {
	Name         string `json:"name" binding:"required,max=50"`
	Announcement string `json:"announcement" binding:"max=200"`
}

func (h *ChatGroupHandler) UpdateGroup(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	var req updateGroupReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	if err := h.svc.UpdateGroup(c.Request.Context(), userID, id, req.Name, req.Announcement); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

func (h *ChatGroupHandler) DisbandGroup(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	if err := h.svc.DisbandGroup(c.Request.Context(), userID, id); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

type addMemberReq struct {
	UserID uint64 `json:"user_id" binding:"required"`
}

func (h *ChatGroupHandler) AddMember(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	var req addMemberReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	if err := h.svc.AddMember(c.Request.Context(), userID, id, req.UserID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

func (h *ChatGroupHandler) KickMember(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	targetID, err := strconv.ParseUint(c.Param("user_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid user_id"})
		return
	}
	if err := h.svc.KickMember(c.Request.Context(), userID, id, targetID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

func (h *ChatGroupHandler) ListMembers(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, total, err := h.svc.ListMembers(c.Request.Context(), userID, id, page, size)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": list, "total": total}})
}

type sendGroupMessageReq struct {
	Content string `json:"content" binding:"required,max=5000"`
}

func (h *ChatGroupHandler) SendMessage(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	var req sendGroupMessageReq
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

func (h *ChatGroupHandler) ListMessages(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, total, err := h.svc.ListMessages(c.Request.Context(), userID, id, page, size)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": list, "total": total}})
}

// RecallMessage 撤回群消息。普通成员仅能撤回自己 2 分钟内的；群主/管理员可撤回任何消息。
func (h *ChatGroupHandler) RecallMessage(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	groupID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	msgID, err := strconv.ParseUint(c.Param("msg_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid msg_id"})
		return
	}
	if err := h.svc.RecallMessage(c.Request.Context(), userID, groupID, msgID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

func (h *ChatGroupHandler) ListMyGroups(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, total, err := h.svc.ListMyGroups(c.Request.Context(), userID, page, size)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": list, "total": total}})
}

func (h *ChatGroupHandler) GetUnreadCounts(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	m, err := h.svc.GetUnreadCounts(c.Request.Context(), userID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": m})
}
