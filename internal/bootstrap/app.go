package bootstrap

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"turtle/internal/adapter/cli"
	"turtle/internal/adapter/http"
	"turtle/internal/adapter/wechat"
	"turtle/internal/agent"
	"turtle/internal/agent/analyzer"
	"turtle/internal/agent/graph"
	"turtle/internal/application"
	"turtle/internal/config"
	"turtle/internal/dispatcher"
	"turtle/internal/domain/game"
	"turtle/internal/domain/puzzle"
	"turtle/internal/infrastructure/llm/codex"
	"turtle/internal/infrastructure/llm/mock"
	"turtle/internal/infrastructure/llm/openai"
	"turtle/internal/infrastructure/persistence/memory"
	"turtle/internal/infrastructure/persistence/postgres"
)

func model(c config.Config) (agent.Model, error) {
	if c.Mode == "demo" {
		return mock.Client{}, nil
	}
	switch c.Backend {
	case "codex":
		path, err := codex.Path()
		return codex.Client{CLI: path, Name: c.CodexModel}, err
	case "deepseek":
		key := os.Getenv("DEEPSEEK_API_KEY")
		if path := os.Getenv("DEEPSEEK_API_KEY_FILE"); path != "" {
			b, err := os.ReadFile(path)
			if err != nil {
				return nil, errors.New("读取 DeepSeek 密钥失败")
			}
			key = string(b)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return nil, errors.New("请配置 DEEPSEEK_API_KEY")
		}
		return openai.Client{Base: "https://api.deepseek.com", Name: "deepseek-v4-flash", Key: key, DisableThinking: true}, nil
	case "api":
		if c.Base == "" || c.Name == "" {
			return nil, errors.New("请设置 LLM_BASE_URL 和 LLM_MODEL")
		}
		return openai.Client{Base: c.Base, Name: c.Name, Key: c.Key}, nil
	default:
		return nil, errors.New("未知后端")
	}
}

func Run(c config.Config) error {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	switch c.Mode {
	case "cloud", "check", "demo", "chat", "wechat", "serve", "analyze":
	default:
		return errors.New("未知模式")
	}
	data, err := os.ReadFile(c.File)
	if err != nil {
		return err
	}
	var p puzzle.Puzzle
	if json.Unmarshal(data, &p) != nil {
		return puzzle.ErrInvalid
	}
	client, err := model(c)
	if err != nil {
		return err
	}
	if c.Mode != "demo" {
		log.Println("判题后端", c.Backend)
	}
	if c.Mode == "check" {
		if c.Backend != "deepseek" {
			return errors.New("check 仅用于 DeepSeek")
		}
		deadline, stop := context.WithTimeout(ctx, 20*time.Second)
		defer stop()
		raw, err := client.Generate(deadline, agent.Request{Prompt: `仅输出 JSON {"ok":true}`, Input: json.RawMessage(`{}`)})
		if err != nil {
			return err
		}
		var check struct{ OK bool }
		if json.Unmarshal(raw, &check) != nil || !check.OK {
			return game.ErrInvalid
		}
		return nil
	}
	if c.Mode == "analyze" {
		deadline, stop := context.WithTimeout(ctx, time.Minute)
		defer stop()
		draft, err := analyzer.Analyze(deadline, client, p)
		if err != nil {
			return err
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(draft)
	}
	if err = p.Validate(); err != nil {
		return err
	}
	workflow, err := graph.New(ctx, client)
	if err != nil {
		return err
	}
	token := wechat.Token(c.Mode)
	addr := "127.0.0.1:18765"
	if c.Mode == "serve" {
		addr, token, err = c.Serve()
		if err != nil {
			return err
		}
	}
	var repo game.Repository
	var store application.LibraryStore
	if c.DatabaseURL != "" && c.Mode != "demo" {
		db, err := sql.Open("pgx", c.DatabaseURL)
		if err != nil {
			return errors.New("数据库配置错误")
		}
		defer db.Close()
		initCtx, stop := context.WithTimeout(ctx, 10*time.Second)
		repo, err = postgres.New(initCtx, db)
		store = postgres.LibraryStore{DB: db}
		stop()
		if err != nil {
			return errors.New("数据库初始化失败，请核对独立游戏库")
		}
	} else {
		log.Print("对局使用内存，重启后需重新建房")
		repo = memory.New()
	}
	slog.Info("服务就绪", "mode", c.Mode, "storage", fmt.Sprintf("%T", repo), "lan", os.Getenv("SOUP_WEB_LISTEN") != "")
	service := application.Service{Repo: repo, Puzzle: p, Judge: workflow}
	queue := dispatcher.New(ctx, service.Handle)
	if c.Mode == "demo" || c.Mode == "chat" {
		return cli.Run(ctx, queue.Handle)
	}
	bridge := httpadapter.New(token, queue.Handle)
	var access application.Access
	if c.Mode == "cloud" {
		access, err = cloudAccess()
		if err != nil {
			return err
		}
	}
	if dsn := os.Getenv("SOUP_LIBRARY_URL"); dsn != "" {
		dsn = strings.Trim(strings.TrimSpace(dsn), "'\"")
		u, parseErr := url.Parse(dsn)
		if parseErr != nil || u.Hostname() == "" || (u.Scheme != "postgresql" && u.Scheme != "postgres") {
			return errors.New("SOUP_LIBRARY_URL 应为 PostgreSQL Internal Database URL")
		}
		_, hasPass := u.User.Password()
		slog.Info("题库地址检查", "internal", strings.HasPrefix(u.Hostname(), "dpg-") && !strings.Contains(u.Hostname(), "."), "credentials", hasPass, "database", len(u.Path) > 1)
		db, err := sql.Open("pgx", dsn)
		if err != nil {
			return errors.New("题库连接配置错误")
		}
		defer db.Close()
		db.SetMaxOpenConns(3)
		store = postgres.LibraryStore{DB: db}
	}
	web, err := webHandler(ctx, service, access, client, store)
	if err != nil {
		return err
	}
	if c.Mode == "cloud" {
		return cloudServer(web)
	}
	mux := http.NewServeMux()
	mux.Handle("/message", bridge)
	mux.Handle("/healthz", bridge)
	mux.HandleFunc("GET /invite-info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		var origin string
		if ip := net.ParseIP(os.Getenv("SOUP_LAN_IP")); ip.IsPrivate() && ip.To4() != nil && os.Getenv("SOUP_WEB_LISTEN") != "" {
			origin = "http://" + ip.String() + ":18766"
		}
		json.NewEncoder(w).Encode(map[string]string{"origin": origin})
	})
	mux.Handle("/", web)
	srv := http.Server{Addr: addr, Handler: mux, ReadTimeout: 10 * time.Second, WriteTimeout: 75 * time.Second}
	if c.Mode == "wechat" {
		return wechat.Run(&srv, token)
	}
	listener, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}
	log.Print("正在监听 ", srv.Addr)
	return srv.Serve(listener)
}
