package agent

import (
	"fmt"
	"math/rand"
	"net/http"
	"runtime"
	"strings"
	"time"

	"github.com/UGRORF/go-musthave-metrics-tpl/internal/config"
	"go.uber.org/zap"
)

type Agent struct {
	httpClient     *http.Client
	baseURL        string
	tempStorage    *tempStorage
	pollInterval   time.Duration
	reportInterval time.Duration
	logger         *zap.SugaredLogger
}

func NewAgent(cfg *config.AgentConfig, logger *zap.SugaredLogger) *Agent {
	addr := cfg.Addr

	if !strings.HasPrefix(addr, "http://") {
		addr = "http://" + addr
	}
	return &Agent{
		httpClient: &http.Client{
			Timeout: time.Second * 5,
		},
		baseURL: addr,
		tempStorage: &tempStorage{
			gauges:   make(map[string]float64),
			counters: make(map[string]int64),
		},
		pollInterval:   time.Second * time.Duration(cfg.PollInterval),
		reportInterval: time.Second * time.Duration(cfg.ReportInterval),
		logger:         logger,
	}
}

func (a *Agent) collectMetrics() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	a.tempStorage.updateGauge("Alloc", float64(m.Alloc))
	a.tempStorage.updateGauge("BuckHashSys", float64(m.BuckHashSys))
	a.tempStorage.updateGauge("Frees", float64(m.Frees))
	a.tempStorage.updateGauge("GCCPUFraction", m.GCCPUFraction)
	a.tempStorage.updateGauge("GCSys", float64(m.GCSys))
	a.tempStorage.updateGauge("HeapAlloc", float64(m.HeapAlloc))
	a.tempStorage.updateGauge("HeapIdle", float64(m.HeapIdle))
	a.tempStorage.updateGauge("HeapInuse", float64(m.HeapInuse))
	a.tempStorage.updateGauge("HeapObjects", float64(m.HeapObjects))
	a.tempStorage.updateGauge("HeapReleased", float64(m.HeapReleased))
	a.tempStorage.updateGauge("HeapSys", float64(m.HeapSys))
	a.tempStorage.updateGauge("LastGC", float64(m.LastGC))
	a.tempStorage.updateGauge("Lookups", float64(m.Lookups))
	a.tempStorage.updateGauge("MCacheInuse", float64(m.MCacheInuse))
	a.tempStorage.updateGauge("MCacheSys", float64(m.MCacheSys))
	a.tempStorage.updateGauge("MSpanInuse", float64(m.MSpanInuse))
	a.tempStorage.updateGauge("MSpanSys", float64(m.MSpanSys))
	a.tempStorage.updateGauge("Mallocs", float64(m.Mallocs))
	a.tempStorage.updateGauge("NextGC", float64(m.NextGC))
	a.tempStorage.updateGauge("NumForcedGC", float64(m.NumForcedGC))
	a.tempStorage.updateGauge("NumGC", float64(m.NumGC))
	a.tempStorage.updateGauge("OtherSys", float64(m.OtherSys))
	a.tempStorage.updateGauge("PauseTotalNs", float64(m.PauseTotalNs))
	a.tempStorage.updateGauge("StackInuse", float64(m.StackInuse))
	a.tempStorage.updateGauge("StackSys", float64(m.StackSys))
	a.tempStorage.updateGauge("Sys", float64(m.Sys))
	a.tempStorage.updateGauge("TotalAlloc", float64(m.TotalAlloc))
	a.tempStorage.updateGauge("RandomValue", rand.Float64())

	a.tempStorage.updateCounter("PollCount", 1)

}

func (a *Agent) sendMetrics() {
	for k, v := range a.tempStorage.gauges {
		url := fmt.Sprintf("%s/update/gauge/%s/%v", a.baseURL, k, v)
		if err := a.sendRequest(url); err != nil {
			a.logger.Errorw("Failed to send metrics for gauge", "name", k, "err", err)
			continue
		}
	}
	for k, v := range a.tempStorage.counters {
		url := fmt.Sprintf("%s/update/counter/%s/%d", a.baseURL, k, v)
		if err := a.sendRequest(url); err != nil {
			a.logger.Errorw("Failed to send metrics for counter", "name", k, "err", err)
			continue
		}
		a.tempStorage.counters[k] = 0
	}

}

func (a *Agent) sendRequest(url string) error {
	request, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "text/plain")
	response, err := a.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", response.StatusCode)
	}
	return nil
}

func (a *Agent) Start() {
	var timer time.Duration

	for {
		time.Sleep(a.pollInterval)
		timer += a.pollInterval
		a.collectMetrics()
		if timer >= a.reportInterval {
			a.sendMetrics()
			timer = 0
		}
	}
}
