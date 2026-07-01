package router

import (
	"context"
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"forum/internal/handler"
	"forum/internal/middleware"
	"forum/internal/repository"
	"forum/internal/service"
	"forum/pkg/auth"
)

// Deps 路由初始化所需依赖
type Deps struct {
	DB        *gorm.DB
	Redis     *redis.Client
	Logger    *slog.Logger
	JWTIssuer *auth.JWTIssuer
	// AuditSvc 审计服务，由 main.go 构造并注入，便于优雅关闭时调用 Close()
	AuditSvc service.AuditService
}

// New 构建路由引擎，注册所有路由
func New(deps Deps) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.Recovery(deps.Logger), middleware.RequestLog(deps.Logger))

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

	// 业务服务层
	authSvc := service.NewAuthService(deps.DB, userRepo, deps.JWTIssuer)
	userSvc := service.NewUserService(deps.DB, userRepo)
	catSvc := service.NewCategoryService(deps.DB, catRepo)
	postSvc := service.NewPostService(deps.DB, postRepo, catRepo, userRepo, subRepo, likeRepo, favRepo, deps.Redis)

	// 通知服务（实现 Notifier 接口，替换 Plan 4/5 的 NoopNotifier）
	notifySvc := service.NewNotificationService(deps.DB, notifyRepo, postRepo, subRepo)

	commentSvc := service.NewCommentService(deps.DB, commentRepo, postRepo, userRepo, subRepo, notifySvc)

	// 业务服务层（Plan 5）— 复用上面的 postRepo / commentRepo / catRepo / notifySvc
	interactionSvc := service.NewInteractionService(deps.DB, likeRepo, favRepo, subRepo, postRepo, commentRepo, catRepo, notifySvc)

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
	cleanup.Start(context.Background())

	// HTTP 处理器层
	health := handler.NewHealthHandler(deps.DB, deps.Redis)
	authH := handler.NewAuthHandler(authSvc, sessionRepo)
	userH := handler.NewUserHandler(userSvc, onlineRepo)
	catH := handler.NewCategoryHandler(catSvc)
	postH := handler.NewPostHandler(postSvc)
	commentH := handler.NewCommentHandler(commentSvc)
	interactionH := handler.NewInteractionHandler(interactionSvc)
	notifyH := handler.NewNotificationHandler(notifySvc)
	convH := handler.NewConversationHandler(convSvc)
	groupH := handler.NewChatGroupHandler(groupSvc)

	// 路由注册
	r.GET("/health", health.Health)

	api := r.Group("/api")
	{
		api.POST("/register", authH.Register)
		api.POST("/login", authH.Login)

		authed := api.Group("")
		authed.Use(middleware.Auth(deps.JWTIssuer, sessionRepo))
		{
			// 登出（将当前 token 加入黑名单）
			authed.POST("/auth/logout", authH.Logout)

			authed.GET("/profile", userH.GetProfile)
			authed.PUT("/profile", userH.UpdateProfile)
			authed.PUT("/password", userH.ChangePassword)

			// 在线状态查询（任何登录用户均可查）
			authed.GET("/users/:id/online", userH.Online)

			// 公共（已登录用户可访问）
			authed.GET("/categories", catH.List)
			authed.GET("/categories/:id", catH.Get)
			authed.GET("/categories/:id/posts", postH.ListByCategory)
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
		}
		}
	}
	return r
}
