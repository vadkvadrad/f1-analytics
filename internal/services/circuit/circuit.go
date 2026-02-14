package circuit

import (
	"context"
	"f1-analytics/internal/models"
	"f1-analytics/internal/repisitories"
)

type service struct {
	circuitRepo repisitories.CircuitRepository
}

// NewService создает новый экземпляр CircuitService
func NewService(circuitRepo repisitories.CircuitRepository) *service {
	return &service{circuitRepo: circuitRepo}
}

// GetOrCreate получает трассу или создает новую
func (s *service) GetOrCreate(ctx context.Context, circuit *models.Circuit) (*models.Circuit, error) {
	if err := s.circuitRepo.CreateOrUpdate(ctx, circuit); err != nil {
		return nil, err
	}
	return circuit, nil
}

// GetByID получает трассу по ID
func (s *service) GetByID(ctx context.Context, id int) (*models.Circuit, error) {
	return s.circuitRepo.FindByID(ctx, id)
}

// Search ищет трассы по имени или локации
func (s *service) Search(ctx context.Context, query string) ([]*models.Circuit, error) {
	return s.circuitRepo.FindByNameOrLocation(ctx, query)
}

