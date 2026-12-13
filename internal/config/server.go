package config

import "flag"

type ServerConfig struct {
	Addr string
}

func NewServerConfig() *ServerConfig {
	cfg := &ServerConfig{}
	flag.StringVar(&cfg.Addr, "a", "localhost:8080", "input endpoint of server")
	flag.Parse()

	return cfg
}
