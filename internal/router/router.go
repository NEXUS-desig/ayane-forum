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

	// 业务服务层
	authSvc := service.NewAuthService(deps.DB, userRepo, deps.JWTIssuer)
	userSvc := service.NewUserService(deps.DB, userRepo)

	// HTTP 处理器层
	health := handler.NewHealthHandler(deps.DB, deps.Redis)
	authH := handler.NewAuthHandler(authSvc)
	userH := handler.NewUserHandler(userSvc)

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

			admin := authed.Group("")
			admin.Use(middleware.RequireRole(2))
			{
				admin.PUT("/role", userH.UpdateRole)
			}
		}
	}
	return r
}
