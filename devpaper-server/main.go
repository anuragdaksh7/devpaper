package main

import (
	"devpaper/config"
	"devpaper/internal/user"
	"devpaper/logger"
	"devpaper/router"
	"log"
)

var _config config.Config

func init() {
	var err error
	_config, err = config.LoadConfig(".")
	if err != nil {
		panic(err)
	}

	logger.InitLogger(_config)
	logger.Logger.Info("Logger initialized")
	config.ConnectDB()
	logger.Logger.Info("DB connection established")
	config.SyncDB()
	logger.Logger.Info("DB sync completed")
	defer logger.Logger.Sync()
}

func main() {
	//_cache := cache.NewInMemoryCache(50)

	userRepo := user.NewUserRepository(config.DB)

	userSvc := user.NewService(userRepo)

	userHandler := user.NewHandler(userSvc)

	router.InitRouter(
		userHandler,
	)
	log.Fatal(router.Start("0.0.0.0:" + _config.PORT))
}
