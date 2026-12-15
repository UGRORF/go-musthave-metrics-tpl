package handler

import (
	"errors"
	"html/template"
	"net/http"
	"strconv"

	models "github.com/UGRORF/go-musthave-metrics-tpl/internal/model"
	"github.com/UGRORF/go-musthave-metrics-tpl/internal/repository"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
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

type MetricService interface {
	UpdateGauge(name string, value float64) error
	UpdateCounter(name string, value int64) error
	GetGauge(name string) (float64, error)
	GetCounter(name string) (int64, error)
	GetAllGauges() (map[string]float64, error)
	GetAllCounters() (map[string]int64, error)
}

type MetricHandler struct {
	metricService MetricService
	logger        *zap.SugaredLogger
}

func NewMetricHandler(metricService MetricService, logger *zap.SugaredLogger) *MetricHandler {
	return &MetricHandler{
		metricService: metricService,
		logger:        logger,
	}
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
			s.logger.Errorw("failed to update counter", "name", nameMetric, "value", value, "err", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	} else if typeMetric == models.Gauge {
		value, err := strconv.ParseFloat(valueMetric, 64)
		if err != nil {
			http.Error(w, "Invalid value", http.StatusBadRequest)
			return
		}
		if err = s.metricService.UpdateGauge(nameMetric, value); err != nil {
			s.logger.Errorw("failed to update gauge", "name", nameMetric, "value", value, "err", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	} else {
		http.Error(w, "Type of metric is wrong", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
}

func (s *MetricHandler) getValueMetricHandler(w http.ResponseWriter, r *http.Request) {
	typeMetric := chi.URLParam(r, "typeMetric")
	nameMetric := chi.URLParam(r, "nameMetric")
	var valueMetric string
	if typeMetric == models.Counter {
		val, err := s.metricService.GetCounter(nameMetric)
		if err != nil {
			if errors.Is(err, repository.ErrMetricNotFound) {
				http.Error(w, "Metric not found", http.StatusNotFound)
				return
			}
			s.logger.Errorw("failed to get counter", "name", nameMetric, "err", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		valueMetric = strconv.FormatInt(val, 10)
	} else if typeMetric == models.Gauge {
		val, err := s.metricService.GetGauge(nameMetric)
		if err != nil {
			if errors.Is(err, repository.ErrMetricNotFound) {
				http.Error(w, "Metric not found", http.StatusNotFound)
				return
			}
			s.logger.Errorw("failed to get gauge", "name", nameMetric, "err", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		valueMetric = strconv.FormatFloat(val, 'f', -1, 64)
	} else {
		http.Error(w, "Type of metric is wrong", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(valueMetric)); err != nil {
		s.logger.Errorw("failed to write response", "name", nameMetric, "err", err)
		return
	}
}

func (s *MetricHandler) getAllMetricsHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.New("metrics").Parse(htmlTemplate)
	if err != nil {
		s.logger.Errorw("failed to parse template", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	type tempMetric struct {
		Gauges   map[string]float64
		Counters map[string]int64
	}

	tempGauges, err := s.metricService.GetAllGauges()
	if err != nil {
		s.logger.Errorw("failed to get all gauges", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	tempCounters, err := s.metricService.GetAllCounters()
	if err != nil {
		s.logger.Errorw("failed to get all counters", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	data := tempMetric{
		Gauges:   tempGauges,
		Counters: tempCounters,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err = tmpl.Execute(w, data); err != nil {
		s.logger.Errorw("failed to execute template", "err", err)
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
		return
	}
}
