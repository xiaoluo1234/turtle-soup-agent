package config

import (
	"flag"
	"os"
)

type Config struct {
	Mode, Backend, File                      string
	Base, Name, Key, CodexModel, DatabaseURL string
}

func Parse() Config {
	var c Config
	flag.StringVar(&c.Mode, "mode", "demo", "demo | chat | wechat | serve | cloud | analyze | check")
	flag.StringVar(&c.File, "puzzle", "puzzle.json", "题目路径")
	flag.StringVar(&c.Backend, "backend", "", "codex、deepseek 或 api")
	flag.Parse()
	if c.File == "puzzle.json" {
		if _, err := os.Stat(c.File); os.IsNotExist(err) {
			c.File = "puzzles/lighthouse.json"
		}
	}
	c.Base = os.Getenv("LLM_BASE_URL")
	if c.Backend == "" {
		c.Backend = "codex"
		if c.Base != "" {
			c.Backend = "api"
		}
	}
	c.Name = os.Getenv("LLM_MODEL")
	c.Key = os.Getenv("LLM_API_KEY")
	c.CodexModel = os.Getenv("SOUP_CODEX_MODEL")
	c.DatabaseURL = os.Getenv("SOUP_DATABASE_URL")
	return c
}
