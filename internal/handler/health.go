package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type HealthHandler struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewHealthHandler(db *gorm.DB, redis *redis.Client) *HealthHandler {
	return &HealthHandler{db: db, redis: redis}
}

func (h *HealthHandler) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 1*time.Second)
	defer cancel()

	status := http.StatusOK
	checks := map[string]string{}

	if sqlDB, err := h.db.DB(); err == nil {
		if err := sqlDB.PingContext(ctx); err == nil {
			checks["mysql"] = "ok"
		} else {
			checks["mysql"] = "fail"
			status = http.StatusServiceUnavailable
		}
	} else {
		checks["mysql"] = "fail"
		status = http.StatusServiceUnavailable
	}

	if err := h.redis.Ping(ctx).Err(); err == nil {
		checks["redis"] = "ok"
	} else {
		checks["redis"] = "fail"
		status = http.StatusServiceUnavailable
	}

	c.JSON(status, gin.H{
		"code": 0,
		"msg":  "ok",
		"data": checks,
	})
}
