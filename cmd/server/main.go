package main

import (
	"flag"
	"fmt"

	"github.com/UGRORF/go-musthave-metrics-tpl/internal/handler"
	"github.com/UGRORF/go-musthave-metrics-tpl/internal/repository"
	"github.com/UGRORF/go-musthave-metrics-tpl/internal/service"
)

func main() {
	addr := flag.String("a", "localhost:8080", "input endpoint of server")
	flag.Parse()
	metricStorage := repository.NewMemStorage()
	metricService := service.NewMetricService(metricStorage)
	metricHandler := handler.NewMetricHandler(metricService)

	server := handler.NewServer(*addr, metricHandler)
	if err := server.Start(); err != nil {
		fmt.Printf("Server failed: %v", err)
	}
}
