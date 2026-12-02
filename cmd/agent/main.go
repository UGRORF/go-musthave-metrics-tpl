package main

import (
	"github.com/UGRORF/go-musthave-metrics-tpl/internal/agent"
	"github.com/UGRORF/go-musthave-metrics-tpl/internal/config"
)

func main() {
	agentConfig := config.NewAgentConfig()

	a := agent.NewAgent(agentConfig)
	a.Start()
}
