package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"forum/internal/middleware"
	"forum/internal/model"
	"forum/internal/service"
	apperr "forum/pkg/errors"
)

// ProfileHandler 公开用户主页 / 关注 / 用户帖子 HTTP 处理器
type ProfileHandler struct {
	profileSvc service.ProfileService
	followSvc  service.FollowService
}

// NewProfileHandler 创建公开主页处理器
func NewProfileHandler(profileSvc service.ProfileService, followSvc service.FollowService) *ProfileHandler {
	return &ProfileHandler{profileSvc: profileSvc, followSvc: followSvc}
}

// GetPublic GET /api/users/:id
func (h *ProfileHandler) GetPublic(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	viewerID := c.GetUint64(middleware.ContextUserID)
	profile, err := h.profileSvc.GetPublic(c.Request.Context(), viewerID, id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": profile})
}

// ListPosts GET /api/users/:id/posts?page=&page_size=
func (h *ProfileHandler) ListPosts(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	page, size := parsePagination(c, 20, 50)
	items, total, err := h.profileSvc.ListPosts(c.Request.Context(), id, page, size)
	if err != nil {
		writeError(c, err)
		return
	}
	if items == nil {
		items = []*model.Post{}
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"items":       items,
		"list":        items, // 兼容现有帖子列表使用的 list 字段
		"total":       total,
		"page":        page,
		"page_size":   size,
		"total_pages": totalPages(total, size),
	}})
}

// Follow POST /api/users/:id/follow
func (h *ProfileHandler) Follow(c *gin.Context) {
	h.toggleFollow(c, true)
}

// Unfollow DELETE /api/users/:id/follow
func (h *ProfileHandler) Unfollow(c *gin.Context) {
	h.toggleFollow(c, false)
}

func (h *ProfileHandler) toggleFollow(c *gin.Context, follow bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	viewerID := c.GetUint64(middleware.ContextUserID)
	var count int64
	if follow {
		count, err = h.followSvc.Follow(c.Request.Context(), viewerID, id)
	} else {
		count, err = h.followSvc.Unfollow(c.Request.Context(), viewerID, id)
	}
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"following":       follow,
		"followers_count": count,
	}})
}

// Followers GET /api/users/:id/followers?page=&page_size=
func (h *ProfileHandler) Followers(c *gin.Context) {
	h.listRelation(c, true)
}

// Following GET /api/users/:id/following?page=&page_size=
func (h *ProfileHandler) Following(c *gin.Context) {
	h.listRelation(c, false)
}

func (h *ProfileHandler) listRelation(c *gin.Context, followers bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	page, size := parsePagination(c, 20, 50)
	var (
		items []*model.User
		total int64
	)
	if followers {
		items, total, err = h.followSvc.Followers(c.Request.Context(), id, page, size)
	} else {
		items, total, err = h.followSvc.Following(c.Request.Context(), id, page, size)
	}
	if err != nil {
		writeError(c, err)
		return
	}
	if items == nil {
		items = []*model.User{}
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"items":       items,
		"total":       total,
		"page":        page,
		"page_size":   size,
		"total_pages": totalPages(total, size),
	}})
}
