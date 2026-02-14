package team

import (
	"context"
	"f1-analytics/internal/models"
	"f1-analytics/internal/repisitories"
)

type service struct {
	teamRepo repisitories.TeamRepository
}

// NewService создает новый экземпляр TeamService
func NewService(teamRepo repisitories.TeamRepository) *service {
	return &service{teamRepo: teamRepo}
}

// GetOrCreate получает команду или создает новую
func (s *service) GetOrCreate(ctx context.Context, team *models.Team) (*models.Team, error) {
	if err := s.teamRepo.CreateOrUpdate(ctx, team); err != nil {
		return nil, err
	}
	return team, nil
}

// GetByID получает команду по ID
func (s *service) GetByID(ctx context.Context, id int) (*models.Team, error) {
	return s.teamRepo.FindByID(ctx, id)
}

// GetByName получает команду по имени
func (s *service) GetByName(ctx context.Context, name string) (*models.Team, error) {
	return s.teamRepo.FindByName(ctx, name)
}

// GetActiveForSeason получает активные команды для сезона
func (s *service) GetActiveForSeason(ctx context.Context, seasonID int) ([]*models.Team, error) {
	return s.teamRepo.FindAllActive(ctx, seasonID)
}

