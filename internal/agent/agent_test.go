package agent

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/UGRORF/go-musthave-metrics-tpl/internal/config"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestTempStorage(t *testing.T) {
	type want struct {
		tempStorage tempStorage
	}
	test := []struct {
		name        string
		inputGauges []struct {
			k string
			v float64
		}
		inputCounter []struct {
			k string
			v int64
		}
		want want
	}{{
		name: "Test 1: Full Data",
		inputGauges: []struct {
			k string
			v float64
		}{
			{"Sys", 10.5},
			{"Sys", 22.01},
			{"RandomValue", 2.0},
		},
		inputCounter: []struct {
			k string
			v int64
		}{
			{"PollCount", 1},
			{"PollCount", 2},
		},
		want: want{
			tempStorage: tempStorage{
				gauges: map[string]float64{
					"Sys":         22.01,
					"RandomValue": 2.0,
				},
				counters: map[string]int64{
					"PollCount": 3,
				},
			},
		},
	},
		{
			name: "Test 2: Empty Data",
			want: want{
				tempStorage: tempStorage{
					gauges:   make(map[string]float64),
					counters: make(map[string]int64),
				},
			},
		},
	}
	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			testStorage := &tempStorage{
				gauges:   make(map[string]float64),
				counters: make(map[string]int64),
			}

			for _, g := range tt.inputGauges {
				testStorage.updateGauge(g.k, g.v)
			}
			for _, c := range tt.inputCounter {
				testStorage.updateCounter(c.k, c.v)
			}

			assert.Equal(t, tt.want.tempStorage.counters, testStorage.counters)
			assert.Equal(t, tt.want.tempStorage.gauges, testStorage.gauges)
		})
	}

}

func TestAgent_CollectMetrics(t *testing.T) {

	tests := []struct {
		name          string
		countGauges   int
		pollTimes     int
		wantPollCount int64
		expectedKeys  []string
	}{
		{
			name:          "Test 1: Full collection once",
			countGauges:   28,
			pollTimes:     1,
			wantPollCount: 1,
			expectedKeys: []string{"Alloc", "BuckHashSys", "Frees", "GCCPUFraction", "GCSys",
				"HeapAlloc", "HeapIdle", "HeapInuse", "HeapObjects", "HeapReleased",
				"HeapSys", "LastGC", "Lookups", "MCacheInuse", "MCacheSys",
				"MSpanInuse", "MSpanSys", "Mallocs", "NextGC", "NumForcedGC",
				"NumGC", "OtherSys", "PauseTotalNs", "StackInuse", "StackSys",
				"Sys", "TotalAlloc", "RandomValue"},
		},
		{
			name:          "Test 2: Full collection twice",
			countGauges:   28,
			pollTimes:     2,
			wantPollCount: 2,
			expectedKeys: []string{"Alloc", "BuckHashSys", "Frees", "GCCPUFraction", "GCSys",
				"HeapAlloc", "HeapIdle", "HeapInuse", "HeapObjects", "HeapReleased",
				"HeapSys", "LastGC", "Lookups", "MCacheInuse", "MCacheSys",
				"MSpanInuse", "MSpanSys", "Mallocs", "NextGC", "NumForcedGC",
				"NumGC", "OtherSys", "PauseTotalNs", "StackInuse", "StackSys",
				"Sys", "TotalAlloc", "RandomValue"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agentConfig := &config.AgentConfig{
				Addr:           "localhost:8080",
				ReportInterval: 10,
				PollInterval:   2,
			}
			agent := NewAgent(agentConfig, zap.NewNop().Sugar())
			for i := 0; i < tt.pollTimes; i++ {
				agent.collectMetrics()
			}

			assert.Len(t, agent.tempStorage.gauges, tt.countGauges)
			assert.Equal(t, tt.wantPollCount, agent.tempStorage.counters["PollCount"])

			for _, key := range tt.expectedKeys {
				assert.Contains(t, agent.tempStorage.gauges, key)
			}
		})
	}
}

func TestAgent_SendMetrics(t *testing.T) {
	type want struct {
		paths       []string
		contentType string
		method      string
	}
	test := []struct {
		name        string
		tempStorage tempStorage
		want        want
	}{
		{
			name: "Test 1: Positive data",
			tempStorage: tempStorage{
				gauges: map[string]float64{
					"testGauge1": 10.5,
					"testGauge2": 30.533,
					"testGauge3": 42.42,
				},
				counters: map[string]int64{
					"testCounter1": 1,
					"testCounter2": 2,
					"testCounter3": 10,
				},
			},
			want: want{
				paths: []string{
					"/update/gauge/testGauge1/10.5",
					"/update/gauge/testGauge2/30.533",
					"/update/gauge/testGauge3/42.42",
					"/update/counter/testCounter1/1",
					"/update/counter/testCounter2/2",
					"/update/counter/testCounter3/10",
				},
				contentType: "text/plain",
				method:      http.MethodPost,
			},
		},
		{
			name: "Test 2: Empty data",
			tempStorage: tempStorage{
				gauges:   map[string]float64{},
				counters: map[string]int64{},
			},
			want: want{
				paths:       nil,
				contentType: "text/plain",
				method:      http.MethodPost,
			},
		},
		{
			name: "Test 3: negative data",
			tempStorage: tempStorage{
				gauges: map[string]float64{
					"testGauge1": -132.51,
				},
				counters: map[string]int64{
					"testCounter1": -21,
				},
			},
			want: want{
				paths: []string{
					"/update/gauge/testGauge1/-132.51",
					"/update/counter/testCounter1/-21",
				},
				contentType: "text/plain",
				method:      http.MethodPost,
			},
		},
	}
	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			var receivedPaths []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tt.want.method, r.Method)
				assert.Equal(t, tt.want.contentType, r.Header.Get("Content-Type"))

				receivedPaths = append(receivedPaths, r.URL.Path)
				w.WriteHeader(http.StatusOK)
			}))
			defer srv.Close()
			agentConfig := &config.AgentConfig{
				Addr:           srv.URL,
				ReportInterval: 10,
				PollInterval:   2,
			}
			agent := NewAgent(agentConfig, zap.NewNop().Sugar())
			agent.tempStorage = &tt.tempStorage
			agent.sendMetrics()
			assert.ElementsMatch(t, tt.want.paths, receivedPaths)
		})
	}
}

func TestAgent_SendRequest(t *testing.T) {
	type want struct {
		contentType string
		method      string
		expectedErr bool
	}
	test := []struct {
		name string
		path string
		code int
		want want
	}{
		{
			name: "Test 1: Positive gauge request",
			path: "/update/gauge/testGauge1/10.5",
			code: http.StatusOK,
			want: want{
				contentType: "text/plain",
				method:      http.MethodPost,
				expectedErr: false,
			},
		},
		{
			name: "Test 2: Positive counter request",
			path: "/update/counter/testCounter1/2",
			code: http.StatusOK,
			want: want{
				contentType: "text/plain",
				method:      http.MethodPost,
				expectedErr: false,
			},
		},
		{
			name: "Test 3: Negative request (http.StatusInternalServerError)",
			path: "/update/gauge/testGauge1/-10.5",
			code: http.StatusInternalServerError,
			want: want{
				contentType: "text/plain",
				method:      http.MethodPost,
				expectedErr: true,
			},
		},
		{
			name: "Test 4: Negative request(http.StatusBadRequest)",
			path: "/update/gauge/testGauge1/-10.5",
			code: http.StatusBadRequest,
			want: want{
				contentType: "text/plain",
				method:      http.MethodPost,
				expectedErr: true,
			},
		},
	}
	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tt.want.method, r.Method)
				assert.Equal(t, tt.want.contentType, r.Header.Get("Content-Type"))
				w.WriteHeader(tt.code)
			}))
			defer srv.Close()
			agentConfig := &config.AgentConfig{
				Addr:           srv.URL,
				ReportInterval: 10,
				PollInterval:   2,
			}
			agent := NewAgent(agentConfig, zap.NewNop().Sugar())
			err := agent.sendRequest(srv.URL + tt.path)

			if tt.want.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
