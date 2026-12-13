package repository

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMemStorage_UpdateGauge(t *testing.T) {
	type metric struct {
		name  string
		value float64
	}
	tests := []struct {
		name       string
		operations []metric
		want       map[string]float64
	}{
		{
			name: "Test 1: add and overwrite gauge",
			operations: []metric{
				{name: "Alloc", value: 10.5},
				{name: "Alloc", value: 37.214},
				{name: "Sys", value: 101.1},
			},
			want: map[string]float64{
				"Alloc": 37.214,
				"Sys":   101.1,
			},
		},
		{
			name: "Test 2: negative and zero values",
			operations: []metric{
				{name: "Temp", value: -15.2},
				{name: "Zero", value: 0},
			},
			want: map[string]float64{
				"Temp": -15.2,
				"Zero": 0,
			},
		},
		{
			name:       "Test 3: empty operations",
			operations: nil,
			want:       map[string]float64{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewMemStorage()

			for _, op := range tt.operations {
				s.UpdateGauge(op.name, op.value)
			}

			assert.Equal(t, tt.want, s.gauges)
		})
	}
}

func TestMemStorage_UpdateCounter(t *testing.T) {
	type metric struct {
		name  string
		value int64
	}
	tests := []struct {
		name       string
		operations []metric
		want       map[string]int64
	}{
		{
			name: "Test 1: sum counter values",
			operations: []metric{
				{name: "PollCount", value: 1},
				{name: "PollCount", value: 4},
				{name: "Requests", value: 10},
			},
			want: map[string]int64{
				"PollCount": 5,
				"Requests":  10,
			},
		},
		{
			name: "Test 2: negative and zero values",
			operations: []metric{
				{name: "PollCount", value: 5},
				{name: "PollCount", value: -2},
				{name: "Zero", value: 0},
			},
			want: map[string]int64{
				"PollCount": 3,
				"Zero":      0,
			},
		},
		{
			name:       "Test 3: empty operations",
			operations: nil,
			want:       map[string]int64{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewMemStorage()

			for _, op := range tt.operations {
				s.UpdateCounter(op.name, op.value)
			}

			assert.Equal(t, tt.want, s.counters)
		})
	}
}
