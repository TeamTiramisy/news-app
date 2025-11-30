package main

import (
	"news"
	"news/pkg/handler"
	"news/pkg/repository"
	"news/pkg/service"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

// @title News App API
// @version 1.0
// @description API Server for News Application

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by your JWT token, e.g. "Bearer <token>"
func main() {
	if err := initConfig(); err != nil {
		logrus.Fatalf("init config failed: %v", err.Error())
	}

	db, err := repository.NewPostgresDB(repository.Config{
		Host:     viper.GetString("db.host"),
		Port:     viper.GetString("db.port"),
		Username: viper.GetString("db.username"),
		Password: viper.GetString("db.password"),
		DBName:   viper.GetString("db.dbname"),
		SSLMode:  viper.GetString("db.sslmode"),
	})

	if err != nil {
		logrus.Fatalf("init sqlx.DB failed: %v", err.Error())
	}

	repos := repository.NewRepository(db)
	services := service.NewService(repos)
	handlers := handler.NewHandler(services)

	srv := new(news.Server)
	go func() {
		if err := srv.Run(viper.GetString("port"), handlers.InitRouts()); err != nil {
			logrus.Fatalf("run server failed: %v", err.Error())
		}
	}()

	logrus.Println("News server started")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Println("News server shutting down")

	if err := srv.Shutdown(); err != nil {
		logrus.Fatalf("Error occured while http server: %s", err.Error())
	}

	if err := db.Close(); err != nil {
		logrus.Fatalf("Error occured while closing db: %s", err.Error())
	}
}

func initConfig() error {
	viper.AddConfigPath("configs")
	viper.SetConfigName("config")
	return viper.ReadInConfig()
}
