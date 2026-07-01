package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"forum/internal/middleware"
	"forum/internal/service"
	apperr "forum/pkg/errors"
)

type InteractionHandler struct {
	svc service.InteractionService
}

func NewInteractionHandler(svc service.InteractionService) *InteractionHandler {
	return &InteractionHandler{svc: svc}
}

// LikePost POST /posts/:id/likes
func (h *InteractionHandler) LikePost(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	if err := h.svc.LikePost(c.Request.Context(), userID, postID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// UnlikePost DELETE /posts/:id/likes
func (h *InteractionHandler) UnlikePost(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	if err := h.svc.UnlikePost(c.Request.Context(), userID, postID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// LikeComment POST /comments/:id/likes
func (h *InteractionHandler) LikeComment(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	commentID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	if err := h.svc.LikeComment(c.Request.Context(), userID, commentID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// UnlikeComment DELETE /comments/:id/likes
func (h *InteractionHandler) UnlikeComment(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	commentID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	if err := h.svc.UnlikeComment(c.Request.Context(), userID, commentID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// FavoritePost POST /posts/:id/favorites
func (h *InteractionHandler) FavoritePost(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	if err := h.svc.FavoritePost(c.Request.Context(), userID, postID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// UnfavoritePost DELETE /posts/:id/favorites
func (h *InteractionHandler) UnfavoritePost(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	if err := h.svc.UnfavoritePost(c.Request.Context(), userID, postID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// ListFavorites GET /me/favorites
func (h *InteractionHandler) ListFavorites(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, total, err := h.svc.ListFavorites(c.Request.Context(), userID, page, size)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": list, "total": total}})
}

// SubscribeCategory POST /categories/:id/subscriptions
func (h *InteractionHandler) SubscribeCategory(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	catID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	if err := h.svc.SubscribeCategory(c.Request.Context(), userID, catID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// UnsubscribeCategory DELETE /categories/:id/subscriptions
func (h *InteractionHandler) UnsubscribeCategory(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	catID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	if err := h.svc.UnsubscribeCategory(c.Request.Context(), userID, catID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// SubscribePost POST /posts/:id/subscriptions
func (h *InteractionHandler) SubscribePost(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	if err := h.svc.SubscribePost(c.Request.Context(), userID, postID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// UnsubscribePost DELETE /posts/:id/subscriptions
func (h *InteractionHandler) UnsubscribePost(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": apperr.ErrBadRequest.Code, "msg": "invalid id"})
		return
	}
	if err := h.svc.UnsubscribePost(c.Request.Context(), userID, postID); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}

// ListSubscribedPosts GET /me/subscriptions/posts
func (h *InteractionHandler) ListSubscribedPosts(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, total, err := h.svc.ListSubscribedPosts(c.Request.Context(), userID, page, size)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": list, "total": total}})
}
