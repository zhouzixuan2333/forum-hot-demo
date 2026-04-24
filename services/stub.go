package services

type HeatService struct{}

func NewHeatService() *HeatService {
    return &HeatService{}
}

func (s *HeatService) AddHeatAsync(topicID int64, delta int, reason string) {}