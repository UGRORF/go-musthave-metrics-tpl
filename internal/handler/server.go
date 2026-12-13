package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/UGRORF/go-musthave-metrics-tpl/internal/config"
)

type Server struct {
	httpServer *http.Server
}

func NewServer(cfg *config.ServerConfig, handler *MetricHandler) *Server {
	r := routerInit(handler)
	httpServer := &http.Server{
		Addr:    cfg.Addr,
		Handler: r,
	}
	return &Server{
		httpServer: httpServer,
	}
}

func (s *Server) Start() error {
	fmt.Printf("Starting server on port %s\n", s.httpServer.Addr)
	if err := s.httpServer.ListenAndServe(); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
	return nil
}
