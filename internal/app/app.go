package app

import (
	"log"
	"service-auth/internal/config"
	"service-auth/internal/delivery"
	"service-auth/internal/repository"
	"service-auth/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	_ "github.com/lib/pq"
)

type Application struct {
	Router *gin.Engine
	DB     *sqlx.DB
	cfg    *config.Config
}

func Run() error {
	cfg := config.Load()

	db, err := sqlx.Connect("postgres", cfg.ConnectionString)
	if err != nil {
		return err
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	userSvc := &service.UserService{Repo: *userRepo}
	userHandler := delivery.NewAuthHandler(userSvc)

	router := NewRouter(userHandler)

	log.Println("server is listing on %s", cfg.AppPort)
	return router.Run(":" + cfg.AppPort)
}

//func New() *Application {
//	cfg := config.Load()
//
//	db, err := sqlx.Connect("postgres", cfg.ConnectionString)
//	if err != nil {
//		log.Fatalln("無法連線至資料庫:", err)
//		return nil
//	}
//	defer db.Close()
//
//	// 初始化層級關係
//	userRepo := repository.NewUserRepository(db)
//
//	userSvc := &service.UserService{Repo: *userRepo}
//
//	userHandler := delivery.NewAuthHandler(userSvc)
//
//	router := NewRouter(userHandler)
//
//	return &Application{
//		Router: router,
//		DB:     db,
//		cfg:    cfg,
//	}
//}
//
//func (a *Application) Run() {
//	if err := godotenv.Load(); err != nil {
//		log.Fatal("Error loading .env file")
//	}
//
//	application := New()
//	application.Router.Run(":8080")
//}
