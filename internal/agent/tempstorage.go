package agent

type tempStorage struct {
	gauges   map[string]float64
	counters map[string]int64
}

func (t *tempStorage) updateGauge(name string, value float64) {
	t.gauges[name] = value
}

func (t *tempStorage) updateCounter(name string, value int64) {
	t.counters[name] += value
}
