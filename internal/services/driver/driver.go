package driver

import (
	"context"
	"f1-analytics/internal/models"
	"f1-analytics/internal/repisitories"
)

type service struct {
	driverRepo repisitories.DriverRepository
}

// NewService создает новый экземпляр DriverService
func NewService(driverRepo repisitories.DriverRepository) *service {
	return &service{driverRepo: driverRepo}
}

// GetOrCreate получает пилота или создает нового
func (s *service) GetOrCreate(ctx context.Context, driver *models.Driver) (*models.Driver, error) {
	if err := s.driverRepo.CreateOrUpdate(ctx, driver); err != nil {
		return nil, err
	}
	return driver, nil
}

// GetByID получает пилота по ID
func (s *service) GetByID(ctx context.Context, id int) (*models.Driver, error) {
	return s.driverRepo.FindByID(ctx, id)
}

// GetByName получает пилота по имени
func (s *service) GetByName(ctx context.Context, firstName, lastName string) (*models.Driver, error) {
	return s.driverRepo.FindByName(ctx, firstName, lastName)
}

// GetActiveForSeason получает активных пилотов для сезона
func (s *service) GetActiveForSeason(ctx context.Context, seasonID int) ([]*models.Driver, error) {
	return s.driverRepo.FindAllActive(ctx, seasonID)
}

