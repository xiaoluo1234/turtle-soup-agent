package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	mode := flag.String("mode", "demo", "demo | chat | wechat | serve | analyze")
	file := flag.String("puzzle", "puzzle.json", "题目路径")
	backend := flag.String("backend", "", "codex 或 api，默认使用 codex")
	flag.Parse()
	b, err := os.ReadFile(*file)
	if err != nil {
		log.Fatal(err)
	}
	var p Puzzle
	if json.Unmarshal(b, &p) != nil {
		log.Fatal(invalid)
	}
	model := Model{}
	if *mode != "demo" {
		if *backend == "" {
			*backend = "codex"
			if os.Getenv("LLM_BASE_URL") != "" {
				*backend = "api"
			}
		}
		switch *backend {
		case "codex":
			model.CLI, err = codexPath()
			if err != nil {
				log.Fatal(err)
			}
			model.Name = os.Getenv("SOUP_CODEX_MODEL")
		case "api":
			model = Model{Base: os.Getenv("LLM_BASE_URL"), Name: os.Getenv("LLM_MODEL"), Key: os.Getenv("LLM_API_KEY")}
		default:
			log.Fatal("未知后端")
		}
		log.Println("判题后端", *backend)
	}
	ctx := context.Background()
	if *mode == "analyze" {
		c, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		draft, e := model.analyze(c, p)
		if e != nil {
			log.Fatal(e)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if e = enc.Encode(draft); e != nil {
			log.Fatal(e)
		}
		return
	}
	if err = p.valid(); err != nil {
		log.Fatal(err)
	}
	j := model.judge
	switch *mode {
	case "demo":
		j = demo
	case "chat", "serve", "wechat":
		if model.CLI == "" && (model.Base == "" || model.Name == "") {
			log.Fatal("请设置 LLM_BASE_URL 和 LLM_MODEL")
		}
	default:
		log.Fatal("未知模式")
	}
	play, e := workflow(p, j)
	if e != nil {
		log.Fatal(e)
	}
	store := &Store{}
	token := bridgeToken(*mode)
	if *mode == "serve" && len(token) < 32 {
		log.Fatal("请设置至少32字符的 SOUP_TOKEN")
	}
	if dsn := os.Getenv("SOUP_DATABASE_URL"); dsn != "" && *mode != "demo" {
		store.db, e = sql.Open("pgx", dsn)
		if e != nil {
			log.Fatal("数据库配置错误")
		}
		defer store.db.Close()
		c, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		if store.init(c) != nil {
			log.Fatal("数据库初始化失败，请核对独立游戏库")
		}
	} else {
		log.Print("内存模式，退出后进度丢失")
	}
	a := start(ctx, play, store, token)
	if *mode == "serve" || *mode == "wechat" {
		srv := http.Server{Addr: "127.0.0.1:18765", Handler: a, ReadTimeout: 10 * time.Second, WriteTimeout: 55 * time.Second}
		if *mode == "wechat" {
			if err := wechat(&srv, token); err != nil {
				log.Fatal(err)
			}
			return
		}
		listener, err := net.Listen("tcp", srv.Addr)
		if err != nil {
			log.Fatal(err)
		}
		log.Print("正在监听 ", srv.Addr)
		log.Fatal(srv.Serve(listener))
	}
	fmt.Println("每行输入 群名 用户 消息，例如 A 张三 开始游戏")
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		f := strings.SplitN(scanner.Text(), " ", 3)
		if len(f) != 3 {
			fmt.Println("格式：群名 用户 消息")
			continue
		}
		c, cancel := context.WithTimeout(ctx, 45*time.Second)
		res := a.handle(c, Message{rand.Text(), "cli:" + f[0], f[1], f[2], true})
		cancel()
		if res.err != nil {
			switch {
			case errors.Is(res.err, context.DeadlineExceeded):
				fmt.Println("判题超时，请检查网络和 HTTPS_PROXY。")
			case errors.Is(res.err, invalid):
				fmt.Println("判题格式无效，请重试。")
			default:
				fmt.Println("处理失败，请检查模型登录、网络及存储配置。")
			}
			continue
		}
		fmt.Println(res.Reply)
	}
}
