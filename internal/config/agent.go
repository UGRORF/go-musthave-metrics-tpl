package config

import "flag"

type AgentConfig struct {
	Addr           string
	ReportInterval int
	PollInterval   int
}

func NewAgentConfig() *AgentConfig {
	cfg := &AgentConfig{}

	flag.StringVar(&cfg.Addr, "a", "localhost:8080", "Input URL of Server")
	flag.IntVar(&cfg.ReportInterval, "r", 10, "Frequency of sending metrics to the server")
	flag.IntVar(&cfg.PollInterval, "p", 2, "Frequency of polling metrics from the package")

	flag.Parse()

	return cfg
}
