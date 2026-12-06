package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gear-checklist-api/internal/api"
	"gear-checklist-api/internal/auth"
	"gear-checklist-api/internal/config"
	"gear-checklist-api/internal/db"
	"gear-checklist-api/internal/store"
)

var version = "dev"

func main() {
	command := "serve"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	if len(os.Args) > 2 {
		usage()
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	var err error
	switch command {
	case "serve":
		err = serve(ctx, logger)
	case "migrate":
		err = migrate(ctx, logger)
	case "version", "-v", "--version":
		fmt.Println("gear-api " + version)
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		logger.Error("退出", "err", err)
		stop()
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "用法: gear-api [serve|migrate|version]")
}

func serve(ctx context.Context, logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	dbCfg, err := config.MySQLConfig(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	database, err := db.Open(ctx, dbCfg)
	if err != nil {
		return err
	}
	defer database.Close()
	if err := db.CheckSchema(ctx, database); err != nil {
		return err
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.New(store.New(database), auth.NewTokens(cfg.JWTSecret), logger).Routes(),
		ReadHeaderTimeout: 10 * time.Second,

		ReadTimeout: 60 * time.Second,
		IdleTimeout: 2 * time.Minute,
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- server.ListenAndServe() }()
	logger.Info("API 服务已启动",
		"addr", "http://localhost:"+cfg.Port, "db", dbCfg.Addr+"/"+dbCfg.DBName, "version", version)

	select {
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():

		signal.Reset(os.Interrupt, syscall.SIGTERM)
		logger.Info("正在关闭")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return server.Close()
		}
		logger.Info("已关闭")
		return nil
	}
}

func migrate(ctx context.Context, logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	dbCfg, err := config.MySQLConfig(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	database, err := db.Open(ctx, dbCfg)
	if err != nil {
		return err
	}
	defer database.Close()
	if err := db.Migrate(ctx, database, logger); err != nil {
		return err
	}
	logger.Info("数据库结构已是最新", "db", dbCfg.Addr+"/"+dbCfg.DBName)
	return nil
}
