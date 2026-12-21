package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"forum/internal/middleware"
	"forum/internal/service"
)

// CheckinHandler 签到相关 HTTP 处理器
type CheckinHandler struct {
	svc service.CheckinService
}

// NewCheckinHandler 创建签到处理器
func NewCheckinHandler(svc service.CheckinService) *CheckinHandler {
	return &CheckinHandler{svc: svc}
}

// Status 查询签到状态
func (h *CheckinHandler) Status(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	st, err := h.svc.Status(c.Request.Context(), userID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": st})
}

// Checkin 当日签到（重复签到返回 already=true 且 HTTP 200）
func (h *CheckinHandler) Checkin(c *gin.Context) {
	userID := c.GetUint64(middleware.ContextUserID)
	res, err := h.svc.Checkin(c.Request.Context(), userID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": res})
}
