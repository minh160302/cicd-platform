//go:build !test

package app

import (
	"cicd/control-plane/internal/api"
	"cicd/control-plane/internal/config"
	"cicd/control-plane/internal/infra/cache"
	"cicd/control-plane/internal/infra/mq"
	"cicd/control-plane/internal/middleware"
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	GracefulShutdownTimeout = 30 * time.Second
)

type App struct {
	Env           config.EnvConfig
	Context       context.Context
	RabbitmqQueue *mq.RabbitmqQueue
	RedisCache    *cache.RedisCache
}

func NewApp(env config.EnvConfig) (*App, error) {
	ctx := context.Background()

	rabbitmqQueue, err := mq.NewRabbitmqQueue(ctx, env.BrokerUrl)
	if err != nil {
		log.Fatalf("%s", fmt.Sprintf("rabbitmq coarse queue: %s", err.Error()))
	}

	redisCache := cache.NewRedisCache(redis.NewClient(&redis.Options{
		Addr:     env.RedisUrl,
		Password: env.RedisPassword,
		DB:       0,
	}))

	return &App{
		Context:       ctx,
		Env:           env,
		RabbitmqQueue: rabbitmqQueue,
		RedisCache:    redisCache,
	}, nil
}

func (a *App) Run() {
	server := api.NewServer(a.Context, a.Env, a.RabbitmqQueue, a.RedisCache)

	h := a.setupMiddlewares(api.Handler(server))

	a.setLogLevel()

	s := &http.Server{
		Handler: h,
		Addr:    "0.0.0.0:" + a.Env.Port,
	}

	// Start server in a goroutine
	go func() {
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), GracefulShutdownTimeout)
	defer cancel()

	if err := s.Shutdown(ctx); err != nil {
		log.Fatalf("server forced shutdown: %v", err)
	}

	if err := server.RunnerPool.Shutdown(ctx); err != nil {
		log.Fatalf("runner pool forced shutdown: %v", err)
	}

	if err := a.RabbitmqQueue.Close(); err != nil {
		log.Fatalf("rabbitmq forced shutdown: %v", err)
	}

	if err := a.RedisCache.Close(); err != nil {
		log.Fatalf("redis forced shutdown: %v", err)
	}

	log.Println("server stopped gracefully")
}

func (a *App) setupMiddlewares(h http.Handler) http.Handler {
	h = middleware.LoggingMiddleware(h)
	h = middleware.MetricsMiddleware(h)

	return h
}

func (a *App) setLogLevel() {
	logLevel := a.Env.LogLevel
	if logLevel == slog.LevelDebug.Level().String() {
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})))
	} else if logLevel == slog.LevelError.Level().String() {
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
			Level: slog.LevelError,
		})))
	} else {
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})))
	}
}
