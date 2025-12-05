package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"

	"search_backend/config"
	"search_backend/database"
	"search_backend/models"
	"search_backend/routes"
)

func main() {
	// 加载配置
	config.LoadConfig()

	// 初始化数据库
	database.InitDB()

	// 自动迁移数据库表
	database.AutoMigrate(&models.User{}, &models.Bookmark{})

	// 设置路由
	r := routes.SetupRoutes()

	// 设置 Gin 模式
	gin.SetMode(config.Cfg.AppMode)

	// 启动服务器
	addr := fmt.Sprintf(":%s", config.Cfg.AppPort)
	log.Printf("服务器启动在端口 %s", config.Cfg.AppPort)
	log.Printf("访问地址: http://localhost%s", addr)
	
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}

