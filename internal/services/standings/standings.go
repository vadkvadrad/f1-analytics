package standings

import (
	"context"
	"f1-analytics/internal/models"
	"f1-analytics/internal/repisitories"
)

type service struct {
	standingsRepo repisitories.StandingsRepository
}

// NewService создает новый экземпляр StandingsService
func NewService(standingsRepo repisitories.StandingsRepository) *service {
	return &service{standingsRepo: standingsRepo}
}

// UpdateDriverStanding обновляет позицию пилота в чемпионате
func (s *service) UpdateDriverStanding(ctx context.Context, standing *models.DriverStanding) error {
	return s.standingsRepo.UpsertDriverStanding(ctx, standing)
}

// GetDriverStandings получает все позиции пилотов в чемпионате
func (s *service) GetDriverStandings(ctx context.Context, seasonID int) ([]*models.DriverStanding, error) {
	return s.standingsRepo.FindDriverStandings(ctx, seasonID)
}

// GetDriverPosition получает позицию конкретного пилота
func (s *service) GetDriverPosition(ctx context.Context, seasonID int, driverID int) (int, error) {
	return s.standingsRepo.FindDriverPosition(ctx, seasonID, driverID)
}

// UpdateConstructorStanding обновляет позицию команды в чемпионате
func (s *service) UpdateConstructorStanding(ctx context.Context, standing *models.ConstructorStanding) error {
	return s.standingsRepo.UpsertConstructorStanding(ctx, standing)
}

// GetConstructorStandings получает все позиции команд в чемпионате
func (s *service) GetConstructorStandings(ctx context.Context, seasonID int) ([]*models.ConstructorStanding, error) {
	return s.standingsRepo.FindConstructorStandings(ctx, seasonID)
}

