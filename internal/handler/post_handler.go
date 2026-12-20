package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"forum/internal/middleware"
	"forum/internal/service"
	apperr "forum/pkg/errors"
)

// PostHandler 帖子相关 HTTP 处理器
type PostHandler struct {
	svc service.PostService
}

// NewPostHandler 创建帖子处理器
func NewPostHandler(svc service.PostService) *PostHandler {
	return &PostHandler{svc: svc}
}

type createPostReq struct {
	CategoryID uint64 `json:"category_id" binding:"required"`
	Title      string `json:"title" binding:"required,min=1,max=100"`
	Content    string `json:"content" binding:"required"`
}

// Create 发帖
func (h *PostHandler) Create(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	var req createPostReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	post, err := h.svc.Create(c.Request.Context(), userID, req.CategoryID, req.Title, req.Content)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": post})
}

type updatePostReq struct {
	Title   string `json:"title" binding:"required,min=1,max=100"`
	Content string `json:"content" binding:"required"`
}

// Update 修改帖子
func (h *PostHandler) Update(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	var req updatePostReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	if err := h.svc.Update(c.Request.Context(), userID, id, req.Title, req.Content); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// Delete 删除帖子
func (h *PostHandler) Delete(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	if err := h.svc.Delete(c.Request.Context(), userID, id); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// Get 查看帖子详情
func (h *PostHandler) Get(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	post, err := h.svc.Get(c.Request.Context(), id, userID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": post})
}

// ListByCategory 按版块列出帖子
func (h *PostHandler) ListByCategory(c *gin.Context) {
	catID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, total, err := h.svc.ListByCategory(c.Request.Context(), catID, page, size)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": list, "total": total}})
}

// ListByUser 列出当前用户的帖子；scope=latest 时返回全站最新帖子
func (h *PostHandler) ListByUser(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	if c.Query("scope") == "latest" {
		list, total, err := h.svc.ListLatest(c.Request.Context(), page, size)
		if err != nil {
			writeError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": list, "total": total}})
		return
	}
	list, total, err := h.svc.ListByUser(c.Request.Context(), userID, page, size)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": list, "total": total}})
}

type updateStatusReq struct {
	Status int8 `json:"status" binding:"oneof=0 1 2"`
}

// UpdateStatus 修改帖子状态（版主及以上）
func (h *PostHandler) UpdateStatus(c *gin.Context) {
	operatorID := c.GetUint64(middleware.ContextUserID)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	var req updateStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	if err := h.svc.UpdateStatus(c.Request.Context(), operatorID, id, req.Status); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}
