package config

import (
	"flag"
	"log"
	"os"
	"strconv"
)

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

	if envAddr, ok := os.LookupEnv("ADDRESS"); ok && envAddr != "" {
		cfg.Addr = envAddr
	}
	if envReportInterval, ok := os.LookupEnv("REPORT_INTERVAL"); ok && envReportInterval != "" {
		val, err := strconv.Atoi(envReportInterval)
		if err != nil {
			log.Printf("cannot convert REPORT_INTERVAL(ENV) to int: %v\n", err)
		} else if val <= 0 {
			log.Printf("REPORT_INTERVAL must be positive, got %d\n", val)
		} else {
			cfg.ReportInterval = val
		}
	}

	if envPollInterval, ok := os.LookupEnv("POLL_INTERVAL"); ok && envPollInterval != "" {
		val, err := strconv.Atoi(envPollInterval)
		if err != nil {
			log.Printf("cannot convert POLL_INTERVAL(ENV) to int: %v\n", err)
		} else if val <= 0 {
			log.Printf("POLL_INTERVAL must be positive, got %d\n", val)
		} else {
			cfg.PollInterval = val
		}
	}

	return cfg
}
