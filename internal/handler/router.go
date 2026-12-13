package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func routerInit(metricHandler *MetricHandler) *chi.Mux {
	r := chi.NewRouter()

	r.Post("/update/{typeMetric}/{nameMetric}/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Invalid value", http.StatusBadRequest)
	})
	r.Post("/update/{typeMetric}/{nameMetric}/{valueMetric}", metricHandler.updateHandler)

	r.Get("/value/{typeMetric}/{nameMetric}", metricHandler.getValueMetricHandler)
	r.Get("/", metricHandler.getAllMetricsHandler)

	return r
}
