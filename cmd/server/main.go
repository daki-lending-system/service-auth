package main

import (
	"log"
	"service-auth/internal/app"
)

// @title           Service Auth API
// @version         1.0
// @description     這是一個身分驗證服務的 API 文件
// @host            localhost:8080
// @BasePath        /
func main() {
	log.Println("Starting server...")
	if err := app.Run(); err != nil {
		log.Fatalf("app run error: %v", err)
	}
}
