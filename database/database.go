package database

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"search_backend/config"

	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() {
	var err error
	var dialector gorm.Dialector

	cfg := config.Cfg

	switch cfg.DBType {
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
			cfg.DBUser,
			cfg.DBPass,
			cfg.DBHost,
			cfg.DBPort,
			cfg.DBName,
			cfg.DBCharset,
		)
		dialector = mysql.Open(dsn)
	case "sqlite":
		// 确保目录存在
		dbDir := filepath.Dir(cfg.DBPath)
		if err := os.MkdirAll(dbDir, 0755); err != nil {
			log.Fatalf("创建数据库目录失败: %v", err)
		}
		dialector = sqlite.Open(cfg.DBPath)
	default:
		log.Fatalf("不支持的数据库类型: %s", cfg.DBType)
	}

	// 根据应用模式设置日志级别
	var logLevel logger.LogLevel
	if cfg.AppMode == "debug" {
		logLevel = logger.Info
	} else {
		logLevel = logger.Error
	}

	DB, err = gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})

	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	log.Printf("数据库连接成功 (类型: %s)", cfg.DBType)
}

func AutoMigrate(models ...interface{}) {
	if err := DB.AutoMigrate(models...); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}
	log.Println("数据库迁移完成")
}

