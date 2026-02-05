package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort          string
	ConnectionString string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("找不到 .env 檔案，將使用預設環境變數")
	}

	return &Config{
		AppPort:          getenv("APP_PORT", "8080"),
		ConnectionString: getenv("ConnectionString", ""),
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
