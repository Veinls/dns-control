package config

import "os"

const (
	DefaultServerAddr = ":8080"
	DefaultResolvPath = "/etc/resolv.conf"
	DefaultClientURL  = "http://localhost:8080"
)

type ServerConfig struct {
	Addr       string
	ResolvPath string
}

type ClientConfig struct {
	ServerURL string
}

func NewServerConfig() ServerConfig {
	return ServerConfig{
		Addr:       getEnv("DNS_SERVER_ADDR", DefaultServerAddr),
		ResolvPath: getEnv("RESOLV_CONF_PATH", DefaultResolvPath),
	}
}

func NewClientConfig() ClientConfig {
	return ClientConfig{
		ServerURL: getEnv("DNS_SERVER_URL", DefaultClientURL),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
