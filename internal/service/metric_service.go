package service

type MetricRepository interface {
	UpdateGauge(name string, value float64) error
	UpdateCounter(name string, value int64) error
	GetGauge(name string) (float64, error)
	GetCounter(name string) (int64, error)
	GetAllGauges() (map[string]float64, error)
	GetAllCounters() (map[string]int64, error)
}

type MetricService struct {
	repo MetricRepository
}

func NewMetricService(repo MetricRepository) *MetricService {
	return &MetricService{
		repo: repo,
	}
}

func (s *MetricService) UpdateGauge(name string, value float64) error {
	s.repo.UpdateGauge(name, value)
	return nil
}

func (s *MetricService) UpdateCounter(name string, value int64) error {
	s.repo.UpdateCounter(name, value)
	return nil
}

func (s *MetricService) GetGauge(name string) (float64, error) {
	val, err := s.repo.GetGauge(name)
	return val, err
}

func (s *MetricService) GetCounter(name string) (int64, error) {
	val, err := s.repo.GetCounter(name)
	return val, err
}

func (s *MetricService) GetAllGauges() (map[string]float64, error) {
	vals, err := s.repo.GetAllGauges()
	return vals, err
}

func (s *MetricService) GetAllCounters() (map[string]int64, error) {
	vals, err := s.repo.GetAllCounters()
	return vals, err
}
