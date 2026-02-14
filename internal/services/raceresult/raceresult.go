package raceresult

import (
	"context"
	"f1-analytics/internal/models"
	"f1-analytics/internal/repisitories"
)

type service struct {
	resultRepo repisitories.RaceResultRepository
}

// NewService создает новый экземпляр RaceResultService
func NewService(resultRepo repisitories.RaceResultRepository) *service {
	return &service{resultRepo: resultRepo}
}

// SaveResult сохраняет результат гонки
func (s *service) SaveResult(ctx context.Context, result *models.RaceResult) error {
	return s.resultRepo.CreateOrUpdate(ctx, result)
}

// GetByRaceID получает все результаты гонки
func (s *service) GetByRaceID(ctx context.Context, raceID int) ([]*models.RaceResult, error) {
	return s.resultRepo.FindByRaceID(ctx, raceID)
}

// GetPodium получает подиум гонки
func (s *service) GetPodium(ctx context.Context, raceID int) ([]*models.RaceResult, error) {
	return s.resultRepo.FindPodium(ctx, raceID)
}

// GetWinner получает победителя гонки
func (s *service) GetWinner(ctx context.Context, raceID int) (*models.RaceResult, error) {
	return s.resultRepo.FindWinner(ctx, raceID)
}

// GetSprintResults получает результаты спринта
func (s *service) GetSprintResults(ctx context.Context, raceID int) ([]*models.RaceResult, error) {
	return s.resultRepo.FindSprintResults(ctx, raceID)
}

// GetSprintWinner получает победителя спринта
func (s *service) GetSprintWinner(ctx context.Context, raceID int) (*models.RaceResult, error) {
	return s.resultRepo.FindSprintWinner(ctx, raceID)
}

// GetGrandPrixResults получает результаты основной гонки
func (s *service) GetGrandPrixResults(ctx context.Context, raceID int) ([]*models.RaceResult, error) {
	return s.resultRepo.FindGrandPrixResults(ctx, raceID)
}

// SaveResults сохраняет несколько результатов
func (s *service) SaveResults(ctx context.Context, results []*models.RaceResult) error {
	for _, result := range results {
		if err := s.resultRepo.CreateOrUpdate(ctx, result); err != nil {
			return err
		}
	}
	return nil
}

