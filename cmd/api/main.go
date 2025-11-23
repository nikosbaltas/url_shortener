package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nikosbaltas/url-shortener/internal/config"
	"github.com/nikosbaltas/url-shortener/internal/database"
	"github.com/nikosbaltas/url-shortener/internal/handler"
	"github.com/nikosbaltas/url-shortener/internal/service"
)

func main() {
	cfg, err := config.LoadConfig(".")
	if err != nil {
		log.Fatal("cannot load config", err)
	}

	connPool, err := pgxpool.New(context.Background(), cfg.DBSource)
	if err != nil {
		log.Fatal("cannot connect to db", err)
	}

	defer connPool.Close()

	store := database.New(connPool)
	urlService := service.NewURLService(store)
	urlHandler := handler.NewURLHandler(urlService)

	gin.SetMode(cfg.GinMode)
	r := gin.Default()

	urlHandler.RegisterRoutes(r)

	r.Run(cfg.ServerPort)
}
