package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"go.uber.org/zap"

	"user-api/config"
	generated "user-api/db/sqlc/generated"
	"user-api/internal/handler"
	"user-api/internal/logger"
	"user-api/internal/repository"
	"user-api/internal/routes"
	"user-api/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	logger.Init(os.Getenv("APP_ENV"))
	logg := logger.Get()
	defer logger.Sync()

	db, err := sql.Open("mysql", cfg.DSN())
	if err != nil {
		logg.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		logg.Fatal("database ping failed", zap.Error(err))
	}

	repo := repository.NewUserRepository(generated.New(db))
	svc := service.NewUserService(repo, logg)
	userHandler := handler.NewUserHandler(svc, logg)
	app := routes.RegisterRoutes(userHandler, logg)

	address := ":" + cfg.AppPort
	logg.Info("starting server", zap.String("address", address))
	if err := app.Listen(address); err != nil {
		logg.Fatal("server failed", zap.Error(err))
	}
}
