package router

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"forum/internal/handler"
	"forum/internal/middleware"
)

func New(db *gorm.DB, rdb *redis.Client, logger *slog.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.Recovery(logger), middleware.RequestLog(logger))

	health := handler.NewHealthHandler(db, rdb)
	r.GET("/health", health.Health)
	return r
}
