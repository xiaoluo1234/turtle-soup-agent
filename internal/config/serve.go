package config

import (
	"errors"
	"net/url"
	"os"
	"strings"
)

func readSecret(path string) (string, error) {
	b, err := os.ReadFile(path)
	value := strings.TrimSpace(string(b))
	if err != nil || len(value) < 32 {
		return "", errors.New("无法读取服务密钥或长度不足")
	}
	return value, nil
}

// Serve uses loopback unless the container explicitly overrides the bind address.
func (c *Config) Serve() (string, string, error) {
	addr := os.Getenv("SOUP_LISTEN")
	if addr == "" {
		addr = "127.0.0.1:18765"
	}
	token := os.Getenv("SOUP_TOKEN")
	if file := os.Getenv("SOUP_TOKEN_FILE"); file != "" {
		value, err := readSecret(file)
		if err != nil {
			return "", "", err
		}
		token = value
	}
	if len(token) < 32 {
		return "", "", errors.New("请设置至少32字符的 SOUP_TOKEN")
	}
	if file := os.Getenv("SOUP_DB_PASSWORD_FILE"); file != "" {
		pass, err := readSecret(file)
		if err != nil {
			return "", "", err
		}
		dsn := url.URL{Scheme: "postgres", User: url.UserPassword("soup", pass), Host: "db:5432", Path: "/soup", RawQuery: "sslmode=disable"}
		c.DatabaseURL = dsn.String()
	}
	return addr, token, nil
}
