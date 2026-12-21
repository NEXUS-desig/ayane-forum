package router

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"forum/internal/handler"
	"forum/internal/middleware"
	"forum/internal/repository"
	"forum/internal/service"
	"forum/internal/webui"
	"forum/pkg/auth"
	"forum/pkg/captcha"
	"forum/pkg/email"
)

// Deps 路由初始化所需依赖
type Deps struct {
	DB        *gorm.DB
	Redis     *redis.Client
	Logger    *slog.Logger
	JWTIssuer *auth.JWTIssuer
	// Mailer 邮件发送器，用于邮箱验证码注册（可为 nil）
	Mailer *email.Sender
	// CaptchaMgr 图形验证码管理器，用于注册/登录/发送验证码的人机验证
	CaptchaMgr *captcha.Manager
	// AuditSvc 审计服务，由 main.go 构造并注入，便于优雅关闭时调用 Close()
	AuditSvc service.AuditService
	// UploadDir 文件上传目录
	UploadDir string
	// UploadMaxSize 头像上传大小上限（字节），<=0 时使用 5MB
	UploadMaxSize int64
	// WebDir 构建后的前端目录（web/dist），空则关闭 SPA 服务
	WebDir string
	// BackupSvc 数据库定时备份服务，可为 nil（备份禁用）
	BackupSvc *service.BackupService
	// ShutdownCtx 进程退出时取消，用于停止后台定时任务（如通知清理）；nil 时使用 Background
	ShutdownCtx context.Context
}

// New 构建路由引擎，注册所有路由
func New(deps Deps) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	r := gin.New()
	// 仅信任本机反向代理（部署指南中的 nginx 监听 127.0.0.1），
	// 避免任意来源伪造 X-Forwarded-For 绕过按 IP 限流、污染审计 IP。
	_ = r.SetTrustedProxies([]string{"127.0.0.1", "::1"})
	// 请求体大小上限：头像上传上限 + 1MB multipart 开销，且不低于 8MB（覆盖长帖子 JSON）
	uploadMax := deps.UploadMaxSize
	if uploadMax <= 0 {
		uploadMax = 5 << 20
	}
	bodyLimit := uploadMax + (1 << 20)
	if bodyLimit < 8<<20 {
		bodyLimit = 8 << 20
	}
	r.Use(
		middleware.Recovery(deps.Logger),
		middleware.RequestLog(deps.Logger),
		middleware.SecurityHeaders(),
		middleware.BodyLimit(bodyLimit),
	)

	// 数据访问层
	userRepo := repository.NewUserRepository(deps.DB)
	catRepo := repository.NewCategoryRepository(deps.DB)
	postRepo := repository.NewPostRepository(deps.DB)
	commentRepo := repository.NewCommentRepository(deps.DB)

	// 数据访问层（Plan 5：点赞 / 收藏 / 订阅）— 提前创建，供 PostService/CommentService 自动订阅
	likeRepo := repository.NewLikeRepository(deps.DB)
	favRepo := repository.NewFavoriteRepository(deps.DB)
	subRepo := repository.NewSubscriptionRepository(deps.DB)

	// 数据访问层（Plan 6：通知）
	notifyRepo := repository.NewNotificationRepository(deps.DB)

	// 数据访问层（Plan 7：单聊私信 + 在线状态）
	convRepo := repository.NewConversationRepository(deps.DB)
	onlineRepo := repository.NewOnlineRepository(deps.Redis)

	// 数据访问层（Plan 8：群聊）
	groupRepo := repository.NewChatGroupRepository(deps.DB)

	// 数据访问层（Plan 9：JWT 黑名单）
	sessionRepo := repository.NewSessionRepository(deps.Redis)

	// 数据访问层（社区：圈子 / 关注 / 签到 / 经验）
	circleRepo := repository.NewCircleRepository(deps.DB)
	followRepo := repository.NewFollowRepository(deps.DB)
	checkinRepo := repository.NewCheckinRepository(deps.DB)
	expRepo := repository.NewExpRepository(deps.DB)

	// 业务服务层
	authSvc := service.NewAuthService(deps.DB, userRepo, deps.JWTIssuer, deps.Redis, deps.Mailer)
	userSvc := service.NewUserService(deps.DB, userRepo, deps.Redis)
	catSvc := service.NewCategoryService(deps.DB, catRepo, circleRepo)
	postSvc := service.NewPostService(deps.DB, postRepo, catRepo, userRepo, subRepo, likeRepo, favRepo, deps.Redis)

	// 经验服务（发帖 / 评论 / 点赞 / 签到共用）
	expSvc := service.NewExpService(deps.DB, userRepo, expRepo)
	postSvc.SetExpService(expSvc)

	// 通知服务（实现 Notifier 接口，替换 Plan 4/5 的 NoopNotifier）
	notifySvc := service.NewNotificationService(deps.DB, notifyRepo, postRepo, subRepo)

	commentSvc := service.NewCommentService(deps.DB, commentRepo, postRepo, userRepo, subRepo, notifySvc, likeRepo)
	commentSvc.SetExpService(expSvc)

	// 业务服务层（Plan 5）— 复用上面的 postRepo / commentRepo / catRepo / notifySvc
	interactionSvc := service.NewInteractionService(deps.DB, likeRepo, favRepo, subRepo, postRepo, commentRepo, catRepo, notifySvc, userRepo)
	interactionSvc.SetExpService(expSvc)

	// 业务服务层（社区：关注 / 公开主页 / 签到 / 排行榜）
	followSvc := service.NewFollowService(followRepo, userRepo, notifyRepo)
	profileSvc := service.NewProfileService(userRepo, followRepo, postRepo, commentRepo, postSvc)
	checkinSvc := service.NewCheckinService(deps.DB, userRepo, checkinRepo, expRepo, expSvc)
	leaderboardSvc := service.NewLeaderboardService(expRepo, postRepo, commentRepo, checkinRepo, userRepo)

	// 业务服务层（Plan 7：单聊私信）
	convSvc := service.NewConversationService(deps.DB, convRepo, onlineRepo, userRepo)

	// 业务服务层（Plan 8：群聊）
	groupSvc := service.NewChatGroupService(deps.DB, groupRepo, onlineRepo, userRepo)

	// 注入审计服务到各业务 service（setter 注入，构造函数签名不变）
	if deps.AuditSvc != nil {
		postSvc.SetAudit(deps.AuditSvc)
		commentSvc.SetAudit(deps.AuditSvc)
		userSvc.SetAudit(deps.AuditSvc)
		catSvc.SetAudit(deps.AuditSvc)
		groupSvc.SetAudit(deps.AuditSvc)
	}

	// 启动已读通知定时清理（每 24 小时，保留 90 天）
	cleanup := service.NewCleanupService(notifyRepo)
	shutdownCtx := deps.ShutdownCtx
	if shutdownCtx == nil {
		shutdownCtx = context.Background()
	}
	cleanup.Start(shutdownCtx)

	// HTTP 处理器层
	health := handler.NewHealthHandler(deps.DB, deps.Redis)
	authH := handler.NewAuthHandler(authSvc, sessionRepo, deps.CaptchaMgr)
	userH := handler.NewUserHandler(userSvc, onlineRepo, deps.UploadDir, deps.UploadMaxSize)
	catH := handler.NewCategoryHandler(catSvc)
	postH := handler.NewPostHandler(postSvc)
	commentH := handler.NewCommentHandler(commentSvc)
	interactionH := handler.NewInteractionHandler(interactionSvc)
	notifyH := handler.NewNotificationHandler(notifySvc)
	convH := handler.NewConversationHandler(convSvc)
	groupH := handler.NewChatGroupHandler(groupSvc)
	captchaH := handler.NewCaptchaHandler(deps.CaptchaMgr)
	backupH := handler.NewBackupHandler(deps.BackupSvc)
	profileH := handler.NewProfileHandler(profileSvc, followSvc)
	checkinH := handler.NewCheckinHandler(checkinSvc)
	feedH := handler.NewFeedHandler(postSvc)
	leaderboardH := handler.NewLeaderboardHandler(leaderboardSvc)

	// 路由注册
	r.GET("/health", health.Health)
	// 轻量健康检查：不暴露数据库/缓存细节，供外部 uptime 监控使用
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	// 论坛内容需登录后浏览，整站不允许搜索引擎抓取
	r.GET("/robots.txt", func(c *gin.Context) {
		c.Header("Cache-Control", "public, max-age=3600")
		c.String(http.StatusOK, "User-agent: *\nDisallow: /\n")
	})

	api := r.Group("/api")
	{
		// 认证类接口按 IP 限流（进程内兜底；验证码、邮箱验证码另有业务级限流/次数限制）
		api.GET("/captcha", middleware.NewRateLimiter(60, time.Minute).Middleware(), captchaH.Generate)
		api.POST("/register", middleware.NewRateLimiter(20, time.Minute).Middleware(), authH.Register)
		api.POST("/register/email", middleware.NewRateLimiter(20, time.Minute).Middleware(), authH.RegisterByEmail)
		api.POST("/auth/send-code", middleware.NewRateLimiter(10, time.Minute).Middleware(), authH.SendCode)
		api.POST("/login", middleware.NewRateLimiter(30, time.Minute).Middleware(), authH.Login)

		authed := api.Group("")
		authed.Use(middleware.Auth(deps.JWTIssuer, sessionRepo, userRepo))
		{
			// 登出（将当前 token 加入黑名单）
			authed.POST("/auth/logout", authH.Logout)

			authed.GET("/profile", userH.GetProfile)
			authed.PUT("/profile", userH.UpdateProfile)
			authed.PUT("/profile/avatar", userH.UploadAvatar)
			authed.GET("/profile/avatars", userH.ListAvatars)
			authed.PUT("/profile/avatars/:id", userH.UseAvatar)
			// 修改密码涉及原密码校验，按 IP 限流防在线暴力破解
			authed.PUT("/password", middleware.NewRateLimiter(10, time.Minute).Middleware(), userH.ChangePassword)

			// 在线状态查询（任何登录用户均可查）
			authed.GET("/users/:id/online", userH.Online)

			// 公开用户主页 / 关注关系
			authed.GET("/users/:id", profileH.GetPublic)
			authed.GET("/users/:id/posts", profileH.ListPosts)
			authed.POST("/users/:id/follow", profileH.Follow)
			authed.DELETE("/users/:id/follow", profileH.Unfollow)
			authed.GET("/users/:id/followers", profileH.Followers)
			authed.GET("/users/:id/following", profileH.Following)

			// 动态流 / 排行榜 / 签到
			authed.GET("/feed", feedH.Feed)
			authed.GET("/leaderboard", leaderboardH.Get)
			authed.GET("/checkin/status", checkinH.Status)
			authed.POST("/checkin", checkinH.Checkin)

			// 公共（已登录用户可访问）
			authed.GET("/categories", catH.List)
			authed.GET("/categories/:id", catH.Get)
			authed.GET("/categories/:id/posts", postH.ListByCategory)
			authed.POST("/categories/:id/membership", catH.JoinMembership)
			authed.DELETE("/categories/:id/membership", catH.LeaveMembership)
			authed.GET("/posts/:id", postH.Get)
			authed.GET("/posts", postH.ListByUser)

			// 普通用户发帖相关
			authed.POST("/posts", postH.Create)
			authed.PUT("/posts/:id", postH.Update)
			authed.DELETE("/posts/:id", postH.Delete)

			// 评论与楼中楼
			authed.POST("/comments", commentH.Create)
			authed.DELETE("/comments/:id", commentH.Delete)
			authed.GET("/posts/:id/comments", commentH.ListByPost)
			authed.GET("/comments/:id/replies", commentH.ListReplies)

			// 点赞（帖子 / 评论）
			authed.POST("/posts/:id/likes", interactionH.LikePost)
			authed.DELETE("/posts/:id/likes", interactionH.UnlikePost)
			authed.POST("/comments/:id/likes", interactionH.LikeComment)
			authed.DELETE("/comments/:id/likes", interactionH.UnlikeComment)

			// 收藏
			authed.POST("/posts/:id/favorites", interactionH.FavoritePost)
			authed.DELETE("/posts/:id/favorites", interactionH.UnfavoritePost)
			authed.GET("/me/favorites", interactionH.ListFavorites)

			// 订阅（版块 / 帖子）
			authed.POST("/categories/:id/subscriptions", interactionH.SubscribeCategory)
			authed.DELETE("/categories/:id/subscriptions", interactionH.UnsubscribeCategory)
			authed.POST("/posts/:id/subscriptions", interactionH.SubscribePost)
			authed.DELETE("/posts/:id/subscriptions", interactionH.UnsubscribePost)
			authed.GET("/me/subscriptions/posts", interactionH.ListSubscribedPosts)

			// 通知
			authed.GET("/notifications/unread", notifyH.ListUnread)
			authed.GET("/notifications/unread/count", notifyH.UnreadCount)
			authed.PUT("/notifications/:id/read", notifyH.MarkRead)
			authed.PUT("/notifications/read-all", notifyH.MarkAllRead)

			// 单聊私信（静态路径在 :id 之前，避免被参数路由抢占）
			authed.POST("/conversations", convH.GetOrCreate)
			authed.POST("/conversations/messages", convH.SendMessageToUser)
			authed.GET("/conversations", convH.List)
			authed.GET("/conversations/unread", convH.GetUnread)
			authed.POST("/conversations/sync-unread", convH.SyncUnread)
			authed.POST("/conversations/:id/messages", convH.SendMessage)
			authed.GET("/conversations/:id/messages", convH.ListMessages)
			authed.PUT("/conversations/:id/read", convH.MarkRead)
			// 撤回私信消息（2 分钟内，仅发送者本人）
			authed.DELETE("/conversations/messages/:msg_id", convH.RecallMessage)

			// 在线状态
			authed.POST("/presence/heartbeat", convH.Heartbeat)
			authed.GET("/presence/online/:user_id", convH.IsOnline)

			// 群聊（静态路径 my-groups / group-unread 排在 :id 之前，避免被参数路由抢占）
			authed.GET("/chat/my-groups", groupH.ListMyGroups)
			authed.GET("/chat/group-unread", groupH.GetUnreadCounts)
			authed.POST("/chat/groups", groupH.CreateGroup)
			authed.PUT("/chat/groups/:id", groupH.UpdateGroup)
			authed.DELETE("/chat/groups/:id", groupH.DisbandGroup)
			authed.POST("/chat/groups/:id/members", groupH.AddMember)
			authed.DELETE("/chat/groups/:id/members/:user_id", groupH.KickMember)
			authed.GET("/chat/groups/:id/members", groupH.ListMembers)
			authed.POST("/chat/groups/:id/messages", groupH.SendMessage)
			authed.GET("/chat/groups/:id/messages", groupH.ListMessages)
			// 撤回群消息（普通成员 2 分钟内自己的；群主/管理员任何消息）
			authed.DELETE("/chat/groups/:id/messages/:msg_id", groupH.RecallMessage)

			// 版主及以上
			mod := authed.Group("")
			mod.Use(middleware.RequireRole(1))
			{
				mod.PUT("/posts/:id/status", postH.UpdateStatus)
			}

			// 管理员
			admin := authed.Group("")
			admin.Use(middleware.RequireRole(2))
			{
				admin.PUT("/categories", catH.Create)
				admin.PUT("/categories/:id", catH.Update)
				admin.DELETE("/categories/:id", catH.Delete)
				admin.PUT("/role", userH.UpdateRole)
				admin.GET("/backups", backupH.List)
				admin.POST("/backups", backupH.Create)
				admin.GET("/backups/:name", backupH.Download)
			}
		}
	}

	// 确保上传目录存在
	avatarDir := filepath.Join(deps.UploadDir, "avatars")
	_ = os.MkdirAll(avatarDir, 0755)
	// 静态文件服务：映射 /uploads/ 到本地 uploads 目录（禁止目录列表，避免枚举头像/文件）
	r.StaticFS("/uploads", gin.Dir(deps.UploadDir, false))

	// 生产环境由同一个进程服务构建后的 SPA（开发时 web.dir 找不到则跳过）
	webui.Register(r, deps.WebDir, deps.Logger)

	return r
}
