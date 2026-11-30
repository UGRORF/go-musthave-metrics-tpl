package handler

import (
	"html/template"
	"net/http"
	"strconv"

	models "github.com/UGRORF/go-musthave-metrics-tpl/internal/model"
	"github.com/UGRORF/go-musthave-metrics-tpl/internal/service"
	"github.com/go-chi/chi/v5"
)

const htmlTemplate = `<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Metrics</title>
</head>
<body>
    <h1>Metrics</h1>
    <h2>Gauges</h2>
    <ul>
        {{range $name, $value := .Gauges}}
            <li>{{$name}}: {{$value}}</li>
        {{end}}
    </ul>
    <h2>Counters</h2>
    <ul>
        {{range $name, $value := .Counters}}
            <li>{{$name}}: {{$value}}</li>
        {{end}}
    </ul>
</body>
</html>`

type MetricHandler struct {
	metricService *service.MetricService
}

func NewMetricHandler(metricService *service.MetricService) *MetricHandler {
	return &MetricHandler{metricService: metricService}
}

func (s *MetricHandler) updateHandler(w http.ResponseWriter, r *http.Request) {
	typeMetric := chi.URLParam(r, "typeMetric")
	nameMetric := chi.URLParam(r, "nameMetric")
	valueMetric := chi.URLParam(r, "valueMetric")

	if nameMetric == "" {
		http.Error(w, "Wrong request. Metric's name is missing", http.StatusNotFound)
		return
	}

	if typeMetric == models.Counter {
		value, err := strconv.ParseInt(valueMetric, 10, 64)
		if err != nil {
			http.Error(w, "Invalid value", http.StatusBadRequest)
			return
		}
		if err = s.metricService.UpdateCounter(nameMetric, value); err != nil {
			http.Error(w, "Invalid value", http.StatusBadRequest)
			return
		}
	} else if typeMetric == models.Gauge {
		value, err := strconv.ParseFloat(valueMetric, 64)
		if err != nil {
			http.Error(w, "Invalid value", http.StatusBadRequest)
			return
		}
		if err = s.metricService.UpdateGauge(nameMetric, value); err != nil {
			http.Error(w, "Invalid value", http.StatusBadRequest)
			return
		}
	} else {
		http.Error(w, "Type of metric is wrong", http.StatusBadRequest)
		return
	}

	w.Header().Set("content-type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
}

func (s *MetricHandler) getValueMetricHandler(w http.ResponseWriter, r *http.Request) {
	typeMetric := chi.URLParam(r, "typeMetric")
	nameMetric := chi.URLParam(r, "nameMetric")
	var valueMetric string
	if typeMetric == models.Counter {
		val, err := s.metricService.GetCounter(nameMetric)
		if err != nil {
			http.Error(w, "Metric not found", http.StatusNotFound)
			return
		}
		valueMetric = strconv.FormatInt(val, 10)
	} else if typeMetric == models.Gauge {
		val, err := s.metricService.GetGauge(nameMetric)
		if err != nil {
			http.Error(w, "Metric not found", http.StatusNotFound)
			return
		}
		valueMetric = strconv.FormatFloat(val, 'f', -1, 64)
	} else {
		http.Error(w, "Type of metric is wrong", http.StatusNotFound)
		return
	}
	w.Header().Set("content-type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(valueMetric))
}

func (s *MetricHandler) getAllMetricsHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.New("metrics").Parse(htmlTemplate)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	type tempMetric struct {
		Gauges   map[string]float64
		Counters map[string]int64
	}

	tempGauges, err := s.metricService.GetAllGauges()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tempCounters, err := s.metricService.GetAllCounters()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := tempMetric{
		Gauges:   tempGauges,
		Counters: tempCounters,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
	}
}
