package repository

import (
	"errors"
	"fmt"
)

var (
	ErrMetricNotFound = errors.New("metric not found")
)

type MemStorage struct {
	gauges   map[string]float64
	counters map[string]int64
}

func NewMemStorage() *MemStorage {
	return &MemStorage{
		gauges:   make(map[string]float64),
		counters: make(map[string]int64),
	}
}

func (s *MemStorage) UpdateGauge(name string, value float64) error {
	s.gauges[name] = value
	return nil
}

func (s *MemStorage) UpdateCounter(name string, value int64) error {
	s.counters[name] += value
	return nil
}

func (s *MemStorage) GetGauge(name string) (float64, error) {
	val, ok := s.gauges[name]
	if !ok {
		return 0, fmt.Errorf("%w: %s", ErrMetricNotFound, name)
	}
	return val, nil
}

func (s *MemStorage) GetCounter(name string) (int64, error) {
	val, ok := s.counters[name]
	if !ok {
		return 0, fmt.Errorf("%w: %s", ErrMetricNotFound, name)
	}
	return val, nil
}

func (s *MemStorage) GetAllGauges() (map[string]float64, error) {
	vals := make(map[string]float64)
	for k, v := range s.gauges {
		vals[k] = v
	}
	return vals, nil
}

func (s *MemStorage) GetAllCounters() (map[string]int64, error) {
	vals := make(map[string]int64)
	for k, v := range s.counters {
		vals[k] = v
	}
	return vals, nil
}
