package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/UGRORF/go-musthave-metrics-tpl/internal/repository"
	"github.com/UGRORF/go-musthave-metrics-tpl/internal/service"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestServer_UpdateHandler(t *testing.T) {
	type want struct {
		code        int
		contentType string
	}
	tests := []struct {
		name   string
		path   string
		method string
		want   want
	}{
		{
			name:   "Test 1: Positive test (counter)",
			path:   "/update/counter/someMetric/527",
			method: http.MethodPost,
			want: want{
				code:        http.StatusOK,
				contentType: "text/plain; charset=utf-8",
			},
		},
		{
			name:   "Test 2: Positive test (gauge)",
			path:   "/update/gauge/someMetric/11.04",
			method: http.MethodPost,
			want: want{
				code:        http.StatusOK,
				contentType: "text/plain; charset=utf-8",
			},
		},
		{
			name:   "Test 3: Positive test (counter). Negative values",
			path:   "/update/counter/someMetric/-527",
			method: http.MethodPost,
			want: want{
				code:        http.StatusOK,
				contentType: "text/plain; charset=utf-8",
			},
		},
		{
			name:   "Test 4: Positive test (gauge). Negative values",
			path:   "/update/gauge/someMetric/-11.04",
			method: http.MethodPost,
			want: want{
				code:        http.StatusOK,
				contentType: "text/plain; charset=utf-8",
			},
		},
		{
			name:   "Test 5: Positive test (counter). Zero values",
			path:   "/update/counter/someMetric/0",
			method: http.MethodPost,
			want: want{
				code:        http.StatusOK,
				contentType: "text/plain; charset=utf-8",
			},
		},
		{
			name:   "Test 6: Positive test (gauge). Zero values",
			path:   "/update/gauge/someMetric/0",
			method: http.MethodPost,
			want: want{
				code:        http.StatusOK,
				contentType: "text/plain; charset=utf-8",
			},
		},
		{
			name:   "Test 7: Negative test. Wrong type of Metric",
			path:   "/update/wrongType/someMetric/527",
			method: http.MethodPost,
			want: want{
				code:        http.StatusBadRequest,
				contentType: "text/plain; charset=utf-8",
			},
		},
		{
			name:   "Test 8: Negative test. Type of metric is empty",
			path:   "/update//someMetric/11.04",
			method: http.MethodPost,
			want: want{
				code:        http.StatusBadRequest,
				contentType: "text/plain; charset=utf-8",
			},
		},
		{
			name:   "Test 9: Negative test (gauge). Name of Metric is empty",
			path:   "/update/gauge//527",
			method: http.MethodPost,
			want: want{
				code:        http.StatusNotFound,
				contentType: "text/plain; charset=utf-8",
			},
		},
		{
			name:   "Test 10: Negative test (counter). Name of Metric is empty",
			path:   "/update/counter//11.04",
			method: http.MethodPost,
			want: want{
				code:        http.StatusNotFound,
				contentType: "text/plain; charset=utf-8",
			},
		},
		{
			name:   "Test 11: Negative test (gauge). Value of Metric is empty",
			path:   "/update/gauge/SomeMetric/",
			method: http.MethodPost,
			want: want{
				code:        http.StatusBadRequest,
				contentType: "text/plain; charset=utf-8",
			},
		},
		{
			name:   "Test 12: Negative test (counter). Value of Metric is empty",
			path:   "/update/counter/SomeMetric/",
			method: http.MethodPost,
			want: want{
				code:        http.StatusBadRequest,
				contentType: "text/plain; charset=utf-8",
			},
		},
		{
			name:   "Test 13: Negative test (counter). Value of Metric has wrong format",
			path:   "/update/counter/SomeMetric/fffsss",
			method: http.MethodPost,
			want: want{
				code:        http.StatusBadRequest,
				contentType: "text/plain; charset=utf-8",
			},
		},
		{
			name:   "Test 14: Negative test (counter). Wrong method",
			path:   "/update/counter/SomeMetric/21",
			method: http.MethodGet,
			want: want{
				code:        http.StatusMethodNotAllowed,
				contentType: "",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()
			metricStorage := repository.NewMemStorage()
			metricService := service.NewMetricService(metricStorage)
			metricHandler := NewMetricHandler(metricService, zap.NewNop().Sugar())
			r := routerInit(metricHandler, zap.NewNop().Sugar())
			r.ServeHTTP(w, request)

			res := w.Result()
			assert.Equal(t, tt.want.code, res.StatusCode, tt.name)
			assert.Equal(t, tt.want.contentType, res.Header.Get("Content-Type"), tt.name)
			defer res.Body.Close()
		})
	}
}
