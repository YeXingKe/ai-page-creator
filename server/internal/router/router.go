package router

import (
	"time"

	"github.com/ai-page-creator/server/internal/constant"
	"github.com/ai-page-creator/server/internal/handler"
	"github.com/ai-page-creator/server/internal/middleware"
	"github.com/ai-page-creator/server/internal/session"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// Handlers 聚合各业务 handler，供路由装配。
type Handlers struct {
	User        *handler.UserHandler
	App         *handler.AppHandler
	ChatHistory *handler.ChatHistoryHandler
	Health      *handler.HealthHandler
	Static      *handler.StaticHandler
}

// Setup 装配路由。所有接口挂在 /api 下（对齐 Java context-path）。
func Setup(store *session.Store, rdb *redis.Client, h Handlers) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORS())
	r.Use(middleware.Session(store))

	api := r.Group("/api")

	// health
	api.GET("/health/", h.Health.Check)

	// user
	user := api.Group("/user")
	{
		user.POST("/register", h.User.Register)
		user.POST("/login", h.User.Login)
		user.GET("/get/login", h.User.GetLoginUser)
		user.POST("/logout", h.User.Logout)
		user.GET("/get/vo", h.User.GetVOByID)
		// admin
		user.POST("/add", middleware.RequireRole(constant.AdminRole), h.User.Add)
		user.GET("/get", middleware.RequireRole(constant.AdminRole), h.User.GetByID)
		user.POST("/delete", middleware.RequireRole(constant.AdminRole), h.User.Delete)
		user.POST("/update", middleware.RequireRole(constant.AdminRole), h.User.Update)
		user.POST("/list/page/vo", middleware.RequireRole(constant.AdminRole), h.User.ListByPage)
	}

	// app
	app := api.Group("/app")
	{
		app.POST("/add", middleware.RequireLogin(), h.App.Add)
		app.POST("/update", middleware.RequireLogin(), h.App.Update)
		app.POST("/delete", middleware.RequireLogin(), h.App.Delete)
		app.GET("/get/vo", h.App.GetVOByID)
		app.POST("/my/list/page/vo", middleware.RequireLogin(), h.App.ListMyByPage)
		app.POST("/good/list/page/vo", h.App.ListGoodByPage)
		app.POST("/deploy", middleware.RequireLogin(), h.App.Deploy)
		app.GET("/download/:appId", middleware.RequireLogin(), h.App.DownloadCode)
		// SSE 生成代码：登录 + 限流 5 次/60s/用户。
		app.GET("/chat/gen/code",
			middleware.RequireLogin(),
			middleware.RateLimit(rdb, middleware.RateLimitUser, 5, 60*time.Second, "AI 对话请求过于频繁，请稍后再试"),
			h.App.ChatToGenCode)
		// admin
		app.POST("/admin/delete", middleware.RequireRole(constant.AdminRole), h.App.AdminDelete)
		app.POST("/admin/update", middleware.RequireRole(constant.AdminRole), h.App.AdminUpdate)
		app.POST("/admin/list/page/vo", middleware.RequireRole(constant.AdminRole), h.App.AdminListByPage)
		app.GET("/admin/get/vo", middleware.RequireRole(constant.AdminRole), h.App.AdminGetVOByID)
	}

	// chatHistory
	chat := api.Group("/chatHistory")
	{
		chat.GET("/app/:appId", middleware.RequireLogin(), h.ChatHistory.ListByApp)
		chat.POST("/admin/list/page/vo", middleware.RequireRole(constant.AdminRole), h.ChatHistory.AdminListByPage)
	}

	// static：部署产物预览。
	api.GET("/static/:deployKey/*filepath", h.Static.Serve)

	return r
}
