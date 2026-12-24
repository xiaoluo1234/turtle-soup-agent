package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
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
	flag.Parse()
	b, err := os.ReadFile(*file)
	if err != nil {
		log.Fatal(err)
	}
	var p Puzzle
	if json.Unmarshal(b, &p) != nil {
		log.Fatal(invalid)
	}
	model := Model{os.Getenv("LLM_BASE_URL"), os.Getenv("LLM_MODEL"), os.Getenv("LLM_API_KEY")}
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
		if model.Base == "" || model.Name == "" {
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
			fmt.Println("判定失败，请检查模型配置或输出格式")
			continue
		}
		fmt.Println(res.Reply)
	}
}
