package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"forum/internal/middleware"
	"forum/internal/model"
	"forum/internal/service"
	apperr "forum/pkg/errors"
)

// FeedHandler 动态流 HTTP 处理器
type FeedHandler struct {
	svc service.PostService
}

// NewFeedHandler 创建动态流处理器
func NewFeedHandler(svc service.PostService) *FeedHandler {
	return &FeedHandler{svc: svc}
}

// Feed GET /api/feed?scope=latest|hot|following&page=1&page_size=10
func (h *FeedHandler) Feed(c *gin.Context) {
	scope := c.DefaultQuery("scope", "latest")
	if scope != "latest" && scope != "hot" && scope != "following" {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "scope 仅支持 latest/hot/following"})
		return
	}
	page, size := parsePagination(c, 10, 50)
	userID := c.GetUint64(middleware.ContextUserID)
	items, total, err := h.svc.ListFeed(c.Request.Context(), userID, scope, page, size)
	if err != nil {
		writeError(c, err)
		return
	}
	if items == nil {
		items = []*model.Post{}
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"items":       items,
		"total":       total,
		"page":        page,
		"page_size":   size,
		"total_pages": totalPages(total, size),
	}})
}
