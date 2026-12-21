package main

import (
	"context"
	"errors"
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
	"forum/pkg/captcha"
	"forum/pkg/db"
	"forum/pkg/email"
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
		&model.AuditLog{},   // Plan 9：审计日志
		&model.UserAvatar{}, // 历史头像
		&model.ExpLog{},     // 经验流水
		&model.CircleMember{},
		&model.Follow{},
		&model.Checkin{},
	); err != nil {
		lg.Error("auto migrate failed", "error", err)
		os.Exit(1)
	}
	// 旧版本 users.email 是唯一索引，空邮箱的管理员会让普通注册撞唯一键；迁移为普通索引。
	if err := db.EnsureUserEmailIndex(gormDB); err != nil {
		lg.Error("ensure user email index failed", "error", err)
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

	// 构造邮件发送器（QQ 邮箱 SMTP）
	var mailer *email.Sender
	if cfg.SMTP.Host != "" {
		mailer = email.NewSender(email.Config{
			Host:     cfg.SMTP.Host,
			Port:     cfg.SMTP.Port,
			Username: cfg.SMTP.Username,
			Password: cfg.SMTP.Password,
			From:     cfg.SMTP.From,
		})
	}

	// 构造图形验证码管理器（Redis 存储答案，注册/登录/发送验证码时校验）
	captchaMgr := captcha.NewManager(rdb)

	// 数据库定时备份（默认每 6 小时，管理员后台可手动触发）
	backupSvc, backupErr := service.NewBackupService(cfg.Backup, cfg.MySQL.DSN, lg)
	if backupErr != nil {
		lg.Warn("database backup disabled", "error", backupErr)
	}
	// 启动前安全提示（不打印密钥内容）
	if len(cfg.JWT.Secret) < 32 {
		lg.Warn("jwt.secret 长度不足 32 位，建议使用强随机密钥")
	}
	if cfg.Admin.Password == "请替换为管理员密码" || len(cfg.Admin.Password) < 8 {
		lg.Warn("admin.password 仍为默认/弱密码，请尽快修改")
	}

	// 后台任务统一使用可取消的 appCtx（备份、通知清理）
	appCtx, appCancel := context.WithCancel(context.Background())
	defer appCancel()
	if backupSvc != nil {
		backupSvc.Start(appCtx)
	}

	r := router.New(router.Deps{
		DB:            gormDB,
		Redis:         rdb,
		Logger:        lg,
		JWTIssuer:     jwtIssuer,
		Mailer:        mailer,
		CaptchaMgr:    captchaMgr,
		AuditSvc:      auditSvc,
		UploadDir:     cfg.Upload.Dir,
		UploadMaxSize: cfg.Upload.MaxSize,
		WebDir:        cfg.Web.Dir,
		BackupSvc:     backupSvc,
		ShutdownCtx:   appCtx,
	})
	srv := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1MB
	}

	listenErr := make(chan error, 1)
	go func() {
		lg.Info("server starting", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			listenErr <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	exitCode := 0
	select {
	case <-quit:
		lg.Info("shutting down...")
	case err := <-listenErr:
		lg.Error("listen failed", "error", err)
		exitCode = 1
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		lg.Error("shutdown failed", "error", err)
	}
	// 先停止后台任务，再关闭数据库/Redis，避免任务在连接关闭后继续写入
	appCancel()
	// 排空审计 channel 中剩余日志后再退出消费 goroutine
	auditSvc.Close()
	lg.Info("audit service closed")

	// 关闭数据库与 Redis 连接
	if sqlDB, err := gormDB.DB(); err == nil {
		_ = sqlDB.Close()
	}
	_ = rdb.Close()
	lg.Info("server stopped")
	if exitCode != 0 {
		os.Exit(exitCode)
	}
}
