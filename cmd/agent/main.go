package main

import (
	"flag"

	"github.com/UGRORF/go-musthave-metrics-tpl/internal/agent"
)

func main() {
	addr := flag.String("a", "localhost:8080", "Input URL of Server")
	reportInterval := flag.Int("r", 10, "Frequency of sending metrics to the server")
	pollInterval := flag.Int("p", 2, "Frequency of polling metrics from the package")

	flag.Parse()

	a := agent.NewAgent(*addr, *reportInterval, *pollInterval)
	a.Start()
}
