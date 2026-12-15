package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

func routerInit(metricHandler *MetricHandler, logger *zap.SugaredLogger) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middlewareWithLogging(logger))

	r.Post("/update/{typeMetric}/{nameMetric}/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Invalid value", http.StatusBadRequest)
	})
	r.Post("/update/{typeMetric}/{nameMetric}/{valueMetric}", metricHandler.updateHandler)

	r.Get("/value/{typeMetric}/{nameMetric}", metricHandler.getValueMetricHandler)
	r.Get("/", metricHandler.getAllMetricsHandler)

	return r
}
