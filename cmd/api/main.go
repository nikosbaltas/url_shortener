package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nikosbaltas/url-shortener/internal/cache"
	"github.com/nikosbaltas/url-shortener/internal/config"
	"github.com/nikosbaltas/url-shortener/internal/database"
	"github.com/nikosbaltas/url-shortener/internal/handler"
	"github.com/nikosbaltas/url-shortener/internal/service"
	"github.com/nikosbaltas/url-shortener/internal/snowflake"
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

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := connPool.Ping(ctx); err != nil {
		log.Fatal("cannot ping db", err)
	}
	log.Println("Succesfully connected to database")

	redisContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	redisClient := cache.NewRedisClient(cache.Config{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	defer redisClient.Close()

	if err := redisClient.Ping(redisContext); err != nil {
		log.Fatal("cannot ping redis", err)
	}
	log.Println("Succesfully initialized redis client")

	sf, err := snowflake.NewGenerator(cfg.NodeId)
	if err != nil {
		log.Fatal("cannot create snowflake generator", err)
	}
	log.Println("Snowflake generator initialized")

	store := database.New(connPool)
	urlService := service.NewURLService(store, sf, redisClient)
	urlHandler := handler.NewURLHandler(urlService, cfg.BaseURL)
	healthHandler := handler.NewHealthHandler(connPool, redisClient)

	gin.SetMode(cfg.GinMode)
	r := gin.Default()

	healthHandler.RegisterRoutes(r)
	urlHandler.RegisterRoutes(r)

	srv := &http.Server{
		Addr:              cfg.ServerPort,
		Handler:           r,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("Starting server on %s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(),
		30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited properly")

}
