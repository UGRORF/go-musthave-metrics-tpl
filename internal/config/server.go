package config

import (
	"flag"
	"os"
)

type ServerConfig struct {
	Addr string
}

func NewServerConfig() *ServerConfig {
	cfg := &ServerConfig{}
	flag.StringVar(&cfg.Addr, "a", "localhost:8080", "input endpoint of server")
	flag.Parse()

	if envAddr, ok := os.LookupEnv("ADDRESS"); ok && envAddr != "" {
		cfg.Addr = envAddr
	}

	return cfg
}
