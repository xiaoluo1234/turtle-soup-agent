package main

import (
	"crypto/rand"
	"errors"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

// Bind before starting the bridge so a port conflict cannot redirect group traffic.
func wechat(srv *http.Server, token string) error {
	if strings.TrimSpace(os.Getenv("SOUP_ROOM")) == "" {
		return errors.New("请设置 SOUP_ROOM 为唯一的测试群名")
	}
	listener, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	cmd := exec.Command("node", "bridge/bot.mjs")
	cmd.Env = []string{"SOUP_TOKEN=" + token}
	for _, key := range []string{"SystemRoot", "USERPROFILE", "HOME", "APPDATA", "LOCALAPPDATA", "TEMP", "TMP", "PATH", "SOUP_ROOM", "SOUP_CHROME", "COMSPEC", "PATHEXT", "ProgramFiles", "ProgramFiles(x86)"} {
		if v, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+v)
		}
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	go srv.Serve(listener)
	return cmd.Run()
}
func bridgeToken(mode string) string {
	if mode == "wechat" {
		return rand.Text() + rand.Text()
	}
	return os.Getenv("SOUP_TOKEN")
}
