package main

import (
	"github.com/UGRORF/go-musthave-metrics-tpl/internal/agent"
	"github.com/UGRORF/go-musthave-metrics-tpl/internal/config"
	"go.uber.org/zap"
)

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		panic("failed to initialize logger")
	}
	defer logger.Sync()

	sugarLogger := logger.Sugar()

	agentConfig := config.NewAgentConfig()

	a := agent.NewAgent(agentConfig, sugarLogger)
	a.Start()
}
