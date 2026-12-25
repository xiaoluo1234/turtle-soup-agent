package bootstrap

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"turtle/internal/agent/graph"
	"turtle/internal/application"
	"turtle/internal/config"
	"turtle/internal/domain/game"
	"turtle/internal/infrastructure/llm/deepseek"
	"turtle/internal/infrastructure/persistence/memory"
	"turtle/internal/infrastructure/persistence/postgres"
)

func Run(c config.Config) error {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	model := deepseek.Client{Base: "https://api.deepseek.com", Name: "deepseek-v4-flash", Key: c.APIKey}
	workflow, err := graph.New(ctx, model)
	if err != nil {
		return err
	}

	var repo game.Repository = memory.New()
	var store application.LibraryStore
	if c.DatabaseURL != "" {
		db, err := sql.Open("pgx", c.DatabaseURL)
		if err != nil {
			return errors.New("对局数据库配置错误")
		}
		defer db.Close()
		initCtx, stop := context.WithTimeout(ctx, 10*time.Second)
		repo, err = postgres.New(initCtx, db)
		stop()
		if err != nil {
			return errors.New("对局数据库初始化失败")
		}
		store = postgres.LibraryStore{DB: db}
	}
	if c.LibraryURL != "" {
		db, err := sql.Open("pgx", c.LibraryURL)
		if err != nil {
			return errors.New("题库连接配置错误")
		}
		defer db.Close()
		db.SetMaxOpenConns(3)
		store = postgres.LibraryStore{DB: db}
	}

	svc := application.Service{Repo: repo, Judge: workflow}
	handler, err := webHandler(ctx, svc, c, model, store)
	if err != nil {
		return err
	}
	server := http.Server{Addr: c.Address, Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, WriteTimeout: 75 * time.Second}
	slog.Info("网页游戏启动", "address", c.Address, "model", model.Name)
	return server.ListenAndServe()
}
