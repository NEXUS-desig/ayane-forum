package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"forum/internal/config"
	"forum/internal/model"
	"forum/internal/repository"
	"forum/internal/router"
	"forum/internal/service"
	"forum/pkg/auth"
	"forum/pkg/db"
	"forum/pkg/logger"
)

func main() {
	cfgPath := "config.yaml"
	if p := os.Getenv("FORUM_CONFIG"); p != "" {
		cfgPath = p
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	lg := logger.Init(cfg.Log.Level, cfg.Log.Dir, cfg.Log.MaxSizeMB, cfg.Log.MaxBackups, cfg.Log.MaxAgeDays)
	slog.SetDefault(lg)

	gormDB, err := db.NewMySQL(cfg.MySQL.DSN, cfg.MySQL.MaxOpenConns, cfg.MySQL.MaxIdleConns)
	if err != nil {
		lg.Error("mysql init failed", "error", err)
		os.Exit(1)
	}
	rdb, err := db.NewRedis(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		lg.Error("redis init failed", "error", err)
		os.Exit(1)
	}

	// 自动迁移数据库表
	if err := gormDB.AutoMigrate(
		&model.User{},
		&model.Category{},
		&model.Post{},
		&model.Comment{},
		&model.PostLike{},
		&model.CommentLike{},
		&model.PostFavorite{},
		&model.CategorySubscription{},
		&model.PostSubscription{},
		&model.Notification{},
		&model.Conversation{},
		&model.Message{},
		&model.ChatGroup{},
		&model.ChatGroupMember{},
		&model.ChatGroupMessage{},
		&model.AuditLog{}, // Plan 9：审计日志
	); err != nil {
		lg.Error("auto migrate failed", "error", err)
		os.Exit(1)
	}

	// 初始化默认管理员
	if err := service.InitAdmin(context.Background(), gormDB, cfg.Admin); err != nil {
		lg.Error("init admin failed", "error", err)
		os.Exit(1)
	}

	// 构造 JWT 签发器
	ttl, err := cfg.JWT.AccessTTLDuration()
	if err != nil {
		lg.Error("invalid jwt ttl", "error", err)
		os.Exit(1)
	}
	jwtIssuer := &auth.JWTIssuer{
		Secret: cfg.JWT.Secret,
		TTL:    ttl,
		Issuer: cfg.JWT.Issuer,
	}

	// Plan 9：构造审计服务（异步 channel 写入 audit_logs）
	auditRepo := repository.NewAuditRepository(gormDB)
	auditSvc := service.NewAuditService(auditRepo, lg)

	r := router.New(router.Deps{
		DB:        gormDB,
		Redis:     rdb,
		Logger:    lg,
		JWTIssuer: jwtIssuer,
		AuditSvc:  auditSvc,
	})
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1MB
	}

	go func() {
		lg.Info("server starting", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			lg.Error("listen failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	lg.Info("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		lg.Error("shutdown failed", "error", err)
	}
	// 排空审计 channel 中剩余日志后再退出消费 goroutine
	auditSvc.Close()
	lg.Info("audit service closed")

	// 关闭数据库与 Redis 连接
	if sqlDB, err := gormDB.DB(); err == nil {
		_ = sqlDB.Close()
	}
	_ = rdb.Close()
	lg.Info("server stopped")
}
