package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/redis/go-redis/v9"

	"saas-starter/apps/api/internal/auth"
	"saas-starter/apps/api/internal/config"
	"saas-starter/apps/api/internal/payment"
	"saas-starter/apps/api/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	sqlDB, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	if err = goose.SetDialect("postgres"); err != nil {
		log.Fatal(err)
	}
	if err = goose.Up(sqlDB, cfg.MigrationsDir); err != nil {
		log.Fatal(err)
	}
	_ = sqlDB.Close()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	redisClient := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer redisClient.Close()
	if err = redisClient.Ping(ctx).Err(); err != nil {
		log.Fatal(err)
	}
	authProviders := auth.NewRegistry()
	paymentProvider := payment.MockProvider{AppURL: cfg.AppURL}
	app := server.New(cfg, pool, redisClient, authProviders, paymentProvider)
	if err = app.EnsureMode(ctx); err != nil {
		log.Fatal(err)
	}
	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app.Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("api listening on %s in %s mode", httpServer.Addr, cfg.Mode)
	log.Fatal(httpServer.ListenAndServe())
}
