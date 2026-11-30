package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func routerInit(metricHandler *MetricHandler) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware)
	//r.Post("/update/{typeMetric}/{nameMetric}/{valueMetric}", metricHandler.updateHandler)

	r.Post("/update/{typeMetric}/{nameMetric}/*", func(w http.ResponseWriter, r *http.Request) {
		val := chi.URLParam(r, "*")
		if val == "" {
			http.Error(w, "Invalid value", http.StatusBadRequest)
			return
		}
		rctx := chi.RouteContext(r.Context())
		rctx.URLParams.Add("valueMetric", val)
		metricHandler.updateHandler(w, r)
	})

	r.Get("/value/{typeMetric}/{nameMetric}", metricHandler.getValueMetricHandler)
	r.Get("/", metricHandler.getAllMetricsHandler)

	return r
}
