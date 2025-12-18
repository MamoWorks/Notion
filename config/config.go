package config

import (
	"os"
	"strconv"
)

// Config 应用配置
type Config struct {
	Port     int
	ProxyURL string
}

// Load 加载配置
func Load() *Config {
	port := 7860
	if p := os.Getenv("PORT"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil {
			port = parsed
		}
	}

	return &Config{
		Port:     port,
		ProxyURL: os.Getenv("PROXY_URL"),
	}
}
