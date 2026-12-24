package codex

import (
	"golang.org/x/sys/windows/registry"
	"net"
	"strconv"
)

// Use only an explicitly enabled, single loopback proxy. Skip PAC and remote hosts.
func localProxy() string {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	enabled, _, err := k.GetIntegerValue("ProxyEnable")
	if err != nil || enabled != 1 {
		return ""
	}
	server, _, err := k.GetStringValue("ProxyServer")
	if err != nil {
		return ""
	}
	host, port, err := net.SplitHostPort(server)
	if err != nil || !net.ParseIP(host).IsLoopback() {
		return ""
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return ""
	}
	return "http://" + server
}
