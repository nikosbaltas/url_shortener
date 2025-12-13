package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nikosbaltas/url-shortener/internal/aggregator"
	"github.com/nikosbaltas/url-shortener/internal/cache"
	"github.com/nikosbaltas/url-shortener/internal/config"
	"github.com/nikosbaltas/url-shortener/internal/database"
	"github.com/nikosbaltas/url-shortener/internal/handler"
	"github.com/nikosbaltas/url-shortener/internal/service"
	"github.com/nikosbaltas/url-shortener/internal/snowflake"
)

func parseLogLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func main() {
	cfg, err := config.LoadConfig(".")
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	// Setup structured logger
	logLevel := parseLogLevel(cfg.LogLevel)
	var logger *slog.Logger

	if cfg.GinMode == "release" {
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: logLevel,
		}))
	} else {
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: logLevel,
		}))
	}
	slog.SetDefault(logger)

	logger.Info("Logger initialized", "level", cfg.LogLevel, "mode", cfg.GinMode)

	poolConfig, err := pgxpool.ParseConfig(cfg.DBSource)
	if err != nil {
		logger.Error("Failed to parse database config", "error", err)
		os.Exit(1)
	}

	// Configure connection pool for high concurrency
	poolConfig.MaxConns = 100
	poolConfig.MinConns = 100
	poolConfig.MaxConnLifetime = 30 * time.Minute
	poolConfig.MaxConnIdleTime = 5 * time.Minute
	poolConfig.HealthCheckPeriod = 1 * time.Minute

	connPool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		logger.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer connPool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := connPool.Ping(ctx); err != nil {
		logger.Error("Failed to ping database", "error", err)
		os.Exit(1)
	}
	logger.Info("Successfully connected to database",
		"max_conns", poolConfig.MaxConns,
		"min_conns", poolConfig.MinConns)

	redisContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	redisClient := cache.NewRedisClient(cache.Config{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	defer redisClient.Close()

	if err := redisClient.Ping(redisContext); err != nil {
		logger.Error("Failed to ping Redis", "error", err)
		os.Exit(1)
	}
	logger.Info("Successfully connected to Redis", "addr", cfg.RedisAddr)

	sf, err := snowflake.NewGenerator(cfg.NodeId)
	if err != nil {
		logger.Error("Failed to create snowflake generator", "error", err, "node_id", cfg.NodeId)
		os.Exit(1)
	}
	logger.Info("Snowflake generator initialized", "node_id", cfg.NodeId)

	store := database.New(connPool)
	urlService := service.NewURLService(store, sf, redisClient, logger)

	clickAggregator := aggregator.NewClickAggregator(
		urlService,
		5*time.Second,
		logger,
	)
	clickAggregator.Start(context.Background())

	urlHandler := handler.NewURLHandler(urlService, cfg.BaseURL, logger, clickAggregator)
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
		logger.Info("Starting server", "addr", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server gracefully...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(),
		30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}

	// Stop the click aggregator and perform final flush
	logger.Info("Stopping click aggregator...")
	stopCtx, stopCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer stopCancel()
	if err := clickAggregator.Stop(stopCtx); err != nil {
		logger.Error("Failed to stop click aggregator", "error", err)
	}

	logger.Info("Server exited properly")

}
