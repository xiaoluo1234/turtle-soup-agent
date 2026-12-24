package config

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServeSecrets(t *testing.T) {
	t.Setenv("SOUP_LISTEN", "")
	t.Setenv("SOUP_TOKEN_FILE", "")
	t.Setenv("SOUP_DB_PASSWORD_FILE", "")
	t.Setenv("SOUP_TOKEN", "short")
	c := Config{}
	if _, _, err := c.Serve(); err == nil {
		t.Fatal("weak token")
	}
	secret := strings.Repeat("x", 32) + "@/#"
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte(secret+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SOUP_TOKEN_FILE", path)
	t.Setenv("SOUP_DB_PASSWORD_FILE", path)
	addr, key, err := c.Serve()
	if err != nil || addr != "127.0.0.1:18765" || key != secret {
		t.Fatal("invalid config")
	}
	db, err := url.Parse(c.DatabaseURL)
	if err != nil || db.Host != "db:5432" {
		t.Fatal("invalid host")
	}
	if p, _ := db.User.Password(); p != secret {
		t.Fatal("invalid password encoding")
	}
}
