package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName   string
	AppPort   string
	AppMode   string
	JWTSecret string
	DBType    string
	DBHost    string
	DBPort    string
	DBUser    string
	DBPass    string
	DBName    string
	DBCharset string
	DBPath    string
}

var Cfg *Config

func LoadConfig() {
	// 加载 .env 文件（如果存在）
	if err := godotenv.Load(); err != nil {
		log.Println("未找到 .env 文件，使用环境变量")
	}

	Cfg = &Config{
		AppName:   getEnv("APP_NAME", "search_backend"),
		AppPort:   getEnv("APP_PORT", "8080"),
		AppMode:   getEnv("APP_MODE", "debug"),
		JWTSecret: getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		DBType:    getEnv("DB_TYPE", "sqlite"),
		DBHost:    getEnv("DB_HOST", "localhost"),
		DBPort:    getEnv("DB_PORT", "3306"),
		DBUser:    getEnv("DB_USER", "root"),
		DBPass:    getEnv("DB_PASSWORD", ""),
		DBName:    getEnv("DB_NAME", "search_db"),
		DBCharset: getEnv("DB_CHARSET", "utf8mb4"),
		DBPath:    getEnv("DB_PATH", "./data/search.db"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

