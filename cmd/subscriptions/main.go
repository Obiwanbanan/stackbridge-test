package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"stackbridge/internal/core/config"
	"stackbridge/internal/core/logger"
	"stackbridge/internal/core/storage"
	apihttp "stackbridge/internal/subscription/http"
	"stackbridge/internal/subscription/store"
	"stackbridge/migrations"
)

func main() {
	logger.Init()

	cfg := initCfg()

	db := initDb(cfg)
	defer db.Close()
	initMigration(db)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	handler := apihttp.NewHandler(store.NewRepo(db.Pool))
	router := apihttp.NewRouter(handler)

	slog.Info("subscriptions service started", "addr", cfg.HTTP.Addr)

	startHTTPServer(ctx, cfg, router)
}

func initCfg() *config.Config {
	cfgPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}

	return cfg
}

func initDb(cfg *config.Config) *storage.DB {
	db, err := storage.NewPostgresDB(context.Background(), cfg.DbConn)
	if err != nil {
		slog.Error("database connection failed", "err", err)
		os.Exit(1)
	}

	return db
}

func initMigration(db *storage.DB) {
	if err := db.Migrate(migrations.FS); err != nil {
		slog.Error("migrations", "err", err)
		os.Exit(1)
	}
}

func startHTTPServer(ctx context.Context, cfg *config.Config, handler http.Handler) {
	srv := &http.Server{
		Addr:         cfg.HTTP.Addr,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("http server", "err", err)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down subscriptions service")

	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		slog.Error("graceful shutdown", "err", err)
	}
}
