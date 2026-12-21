package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"forum/internal/service"
)

// LeaderboardHandler 排行榜 HTTP 处理器
type LeaderboardHandler struct {
	svc service.LeaderboardService
}

// NewLeaderboardHandler 创建排行榜处理器
func NewLeaderboardHandler(svc service.LeaderboardService) *LeaderboardHandler {
	return &LeaderboardHandler{svc: svc}
}

// Get GET /api/leaderboard?period=week|month|all&limit=20
func (h *LeaderboardHandler) Get(c *gin.Context) {
	period := c.DefaultQuery("period", "all")
	limit := 20
	if raw := c.Query("limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			limit = v
		}
	}
	res, err := h.svc.Get(c.Request.Context(), period, limit)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": res})
}
