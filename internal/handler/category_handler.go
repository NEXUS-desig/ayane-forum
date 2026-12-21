package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"forum/internal/middleware"
	"forum/internal/service"
	apperr "forum/pkg/errors"
)

// CategoryHandler 版块管理 HTTP 处理器
type CategoryHandler struct {
	svc service.CategoryService
}

// NewCategoryHandler 创建版块处理器
func NewCategoryHandler(svc service.CategoryService) *CategoryHandler {
	return &CategoryHandler{svc: svc}
}

type categoryReq struct {
	Name        string `json:"name" binding:"required,max=50"`
	Description string `json:"description" binding:"max=200"`
	SortOrder   int    `json:"sort_order"`
}

// Create 创建版块
func (h *CategoryHandler) Create(c *gin.Context) {
	var req categoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	cat, err := h.svc.Create(c.Request.Context(), req.Name, req.Description, req.SortOrder)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": cat})
}

type updateCategoryReq struct {
	Name        *string `json:"name" binding:"omitempty,max=50"`
	Description *string `json:"description" binding:"omitempty,max=200"`
	SortOrder   *int    `json:"sort_order"`
}

// Update 修改版块：未提供的字段保留原值。
func (h *CategoryHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	var req updateCategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": err.Error()})
		return
	}
	existing, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	name, description, sortOrder := existing.Name, existing.Description, existing.SortOrder
	if req.Name != nil && *req.Name != "" {
		name = *req.Name
	}
	if req.Description != nil {
		description = *req.Description
	}
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}
	if err := h.svc.Update(c.Request.Context(), id, name, description, sortOrder); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// Delete 删除版块
func (h *CategoryHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// List 列出版块
func (h *CategoryHandler) List(c *gin.Context) {
	list, err := h.svc.List(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": list})
}

// Get 获取版块详情
func (h *CategoryHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	cat, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": cat})
}

// JoinMembership 加入圈子（幂等）
func (h *CategoryHandler) JoinMembership(c *gin.Context) {
	h.toggleMembership(c, true)
}

// LeaveMembership 退出圈子（幂等）
func (h *CategoryHandler) LeaveMembership(c *gin.Context) {
	h.toggleMembership(c, false)
}

func (h *CategoryHandler) toggleMembership(c *gin.Context, join bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	userID := c.GetUint64(middleware.ContextUserID)
	var count int
	if join {
		count, err = h.svc.Join(c.Request.Context(), id, userID)
	} else {
		count, err = h.svc.Leave(c.Request.Context(), id, userID)
	}
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"joined":       join,
		"member_count": count,
	}})
}
