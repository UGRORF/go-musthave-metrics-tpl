package main

import "github.com/UGRORF/go-musthave-metrics-tpl/internal/agent"

func main() {
	a := agent.NewAgent("http://localhost:8080")
	a.Start()
}
