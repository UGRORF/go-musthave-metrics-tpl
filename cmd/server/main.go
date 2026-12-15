package main

import (
	"github.com/UGRORF/go-musthave-metrics-tpl/internal/config"
	"github.com/UGRORF/go-musthave-metrics-tpl/internal/handler"
	"github.com/UGRORF/go-musthave-metrics-tpl/internal/repository"
	"github.com/UGRORF/go-musthave-metrics-tpl/internal/service"
	"go.uber.org/zap"
)

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		panic("failed to initialize logger")
	}
	defer logger.Sync()

	sugarLogger := logger.Sugar()

	serverConfig := config.NewServerConfig()
	metricStorage := repository.NewMemStorage()
	metricService := service.NewMetricService(metricStorage)
	metricHandler := handler.NewMetricHandler(metricService, sugarLogger)

	server := handler.NewServer(serverConfig, metricHandler, sugarLogger)
	if err := server.Start(); err != nil {
		sugarLogger.Fatalw("Failed to start server", "err", err)
	}
}
