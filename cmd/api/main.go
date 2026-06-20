package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"specforge/config"
	"specforge/internal/adapter/ai"
	httpadapter "specforge/internal/adapter/http"
	"specforge/internal/adapter/repository/postgres"
	"specforge/internal/adapter/repository/redis"
	"specforge/internal/usecase"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	db, err := postgres.NewConnection(postgres.Config{
		Host: cfg.DBHost, Port: cfg.DBPort, User: cfg.DBUser,
		Password: cfg.DBPassword, DBName: cfg.DBName, SSLMode: cfg.DBSSLMode,
	})
	if err != nil {
		log.Fatalf("postgres error: %v", err)
	}
	if err := postgres.AutoMigrate(db); err != nil {
		log.Fatalf("migration error: %v", err)
	}

	cache := redis.NewCacheRepository(cfg.RedisAddr, cfg.RedisPassword, 0)

	projectRepo := postgres.NewProjectRepository(db)
	specRepo := postgres.NewSpecRepository(db)
	llm := ai.NewLLMAdapter(cfg.AIApiURL, cfg.AIApiKey, cfg.AllowedOutboundHosts)

	projectUC := usecase.NewProjectUsecase(projectRepo)
	specUC := usecase.NewSpecUsecase(specRepo, projectRepo, cache, llm)
	scaffoldUC := usecase.NewScaffoldUsecase(specRepo)

	router := httpadapter.NewRouter(httpadapter.Dependencies{
		ProjectUC: projectUC, SpecUC: specUC, ScaffoldUC: scaffoldUC,
		JWTSecret: cfg.JWTSecret, Cache: cache,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second, // mitigação Slowloris
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("api listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
