package config

const (
	DefaultServerAddr = ":8080"
	DefaultResolvPath = "/etc/resolv.conf"
)

type ServerConfig struct {
	Addr       string
	ResolvPath string
}

type ClientConfig struct {
	ServerURL string
}
