package config

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Address, Host                       string
	HostPassword, AdminPassword, APIKey string
	LibraryURL, DatabaseURL             string
}

func Load() (Config, error) {
	c := Config{
		Host:          strings.TrimSpace(os.Getenv("RENDER_EXTERNAL_HOSTNAME")),
		HostPassword:  os.Getenv("SOUP_HOST_PASSWORD"),
		AdminPassword: os.Getenv("SOUP_ADMIN_PASSWORD"),
		APIKey:        strings.TrimSpace(os.Getenv("DEEPSEEK_API_KEY")),
		LibraryURL:    strings.Trim(strings.TrimSpace(os.Getenv("SOUP_LIBRARY_URL")), "'\""),
		DatabaseURL:   os.Getenv("SOUP_DATABASE_URL"),
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "10000"
	}
	if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
		return Config{}, errors.New("PORT 需要是有效端口号")
	}
	if c.Host == "" {
		c.Address = net.JoinHostPort("127.0.0.1", port)
		c.Host = c.Address
	} else {
		c.Address = ":" + port
	}
	if c.APIKey == "" {
		return Config{}, errors.New("请配置 DEEPSEEK_API_KEY")
	}
	if len(strings.TrimSpace(c.HostPassword)) < 12 {
		return Config{}, errors.New("请配置至少 12 位的 SOUP_HOST_PASSWORD")
	}
	if c.AdminPassword == c.HostPassword {
		c.AdminPassword = ""
	}
	if c.LibraryURL != "" {
		u, err := url.Parse(c.LibraryURL)
		if err != nil || u.Hostname() == "" || (u.Scheme != "postgresql" && u.Scheme != "postgres") {
			return Config{}, errors.New("SOUP_LIBRARY_URL 应为 PostgreSQL 连接地址")
		}
	}
	return c, nil
}
