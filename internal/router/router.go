package router

import (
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

	// 业务服务层
	authSvc := service.NewAuthService(deps.DB, userRepo, deps.JWTIssuer)
	userSvc := service.NewUserService(deps.DB, userRepo)
	catSvc := service.NewCategoryService(deps.DB, catRepo)
	postSvc := service.NewPostService(deps.DB, postRepo, catRepo, userRepo, deps.Redis)
	// notifier 占位，Plan 6 替换为真实实现
	notifier := &service.NoopNotifier{Logger: deps.Logger}
	commentSvc := service.NewCommentService(deps.DB, commentRepo, postRepo, userRepo, notifier)

	// HTTP 处理器层
	health := handler.NewHealthHandler(deps.DB, deps.Redis)
	authH := handler.NewAuthHandler(authSvc)
	userH := handler.NewUserHandler(userSvc)
	catH := handler.NewCategoryHandler(catSvc)
	postH := handler.NewPostHandler(postSvc)
	commentH := handler.NewCommentHandler(commentSvc)

	// 路由注册
	r.GET("/health", health.Health)

	api := r.Group("/api")
	{
		api.POST("/register", authH.Register)
		api.POST("/login", authH.Login)

		authed := api.Group("")
		authed.Use(middleware.Auth(deps.JWTIssuer))
		{
			authed.GET("/profile", userH.GetProfile)
			authed.PUT("/profile", userH.UpdateProfile)
			authed.PUT("/password", userH.ChangePassword)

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
