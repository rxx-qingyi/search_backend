package routes

import (
	"search_backend/controllers"
	"search_backend/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()

	// 中间件
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "服务运行正常",
		})
	})

	// 认证路由（不需要 token）
	authController := &controllers.AuthController{}
	r.POST("/auth/login", authController.Login)


	// API 路由组
	api := r.Group("/api/v1")
	{
		// 用户路由（需要认证）
		userController := &controllers.UserController{}
		users := api.Group("/users")
		users.Use(middleware.AuthMiddleware()) // 应用认证中间件
		{
			users.GET("", userController.GetUsers)
			users.GET("/:id", userController.GetUser)
			users.POST("", userController.CreateUser)
			users.PUT("/:id", userController.UpdateUser)
			users.DELETE("/:id", userController.DeleteUser)
		}

		// 收藏网站路由（需要认证）
		bookmarkController := &controllers.BookmarkController{}
		bookmarks := api.Group("/bookmarks")
		bookmarks.Use(middleware.AuthMiddleware()) // 应用认证中间件
		{
			bookmarks.GET("/list", bookmarkController.GetBookmarks) // 获取所有收藏
			bookmarks.GET("/search", bookmarkController.SearchBookmarks) // 搜索接口
			bookmarks.GET("/:id", bookmarkController.GetBookmark) // 获取指定收藏
			bookmarks.POST("/add", bookmarkController.AddBookmark) // 新增收藏接口
			bookmarks.PUT("/:id", bookmarkController.UpdateBookmark) // 更新收藏
			bookmarks.DELETE("/:id", bookmarkController.DeleteBookmark) // 删除收藏
		}
	}

	return r
}

