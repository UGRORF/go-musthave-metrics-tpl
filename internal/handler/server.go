package handler

import (
	"errors"
	"net/http"

	"github.com/UGRORF/go-musthave-metrics-tpl/internal/config"
	"go.uber.org/zap"
)

type Server struct {
	httpServer *http.Server
	logger     *zap.SugaredLogger
}

func NewServer(cfg *config.ServerConfig, handler *MetricHandler, logger *zap.SugaredLogger) *Server {
	r := routerInit(handler, logger)
	httpServer := &http.Server{
		Addr:    cfg.Addr,
		Handler: r,
	}
	return &Server{
		httpServer: httpServer,
		logger:     logger,
	}
}

func (s *Server) Start() error {
	s.logger.Infow("starting http server", "addr", s.httpServer.Addr)
	if err := s.httpServer.ListenAndServe(); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
	return nil
}
