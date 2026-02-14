package race

import (
	"context"
	"f1-analytics/internal/models"
	"f1-analytics/internal/repisitories"
	"time"
)

type service struct {
	raceRepo repisitories.RaceRepository
}

// NewService создает новый экземпляр RaceService
func NewService(raceRepo repisitories.RaceRepository) *service {
	return &service{raceRepo: raceRepo}
}

// GetOrCreate получает гонку или создает новую
func (s *service) GetOrCreate(ctx context.Context, race *models.Race) (*models.Race, error) {
	if err := s.raceRepo.CreateOrUpdate(ctx, race); err != nil {
		return nil, err
	}
	return race, nil
}

// GetByID получает гонку по ID
func (s *service) GetByID(ctx context.Context, id int) (*models.Race, error) {
	return s.raceRepo.FindByID(ctx, id)
}

// GetBySeasonAndRound получает гонку по сезону и раунду
func (s *service) GetBySeasonAndRound(ctx context.Context, seasonID int, round int) (*models.Race, error) {
	return s.raceRepo.FindBySeasonAndRound(ctx, seasonID, round)
}

// GetUpcoming получает ближайшие гонки
func (s *service) GetUpcoming(ctx context.Context, limit int) ([]*models.Race, error) {
	return s.raceRepo.FindUpcoming(ctx, limit)
}

// GetNextUpcoming получает самую ближайшую гонку
func (s *service) GetNextUpcoming(ctx context.Context) (*models.Race, error) {
	return s.raceRepo.FindNextUpcoming(ctx)
}

// GetByDateRange получает гонки в диапазоне дат
func (s *service) GetByDateRange(ctx context.Context, from, to time.Time) ([]*models.Race, error) {
	return s.raceRepo.FindByDateRange(ctx, from, to)
}

// GetAllForSeason получает все гонки сезона
func (s *service) GetAllForSeason(ctx context.Context, seasonID int) ([]*models.Race, error) {
	return s.raceRepo.FindAllForSeason(ctx, seasonID)
}

// UpdateStatus обновляет статус гонки
func (s *service) UpdateStatus(ctx context.Context, raceID int, status string) error {
	return s.raceRepo.UpdateStatus(ctx, raceID, status)
}

// GetSprintWeekends получает все уик-энды со спринтом
func (s *service) GetSprintWeekends(ctx context.Context, seasonID int) ([]*models.Race, error) {
	return s.raceRepo.FindSprintWeekends(ctx, seasonID)
}

// GetRacesWithSprint получает все гонки со спринтом
func (s *service) GetRacesWithSprint(ctx context.Context) ([]*models.Race, error) {
	return s.raceRepo.FindRacesWithSprint(ctx)
}

// UpdateSprintInfo обновляет информацию о спринте
func (s *service) UpdateSprintInfo(ctx context.Context, raceID int, hasSprint bool, sprintDate *time.Time, sprintLaps *int) error {
	return s.raceRepo.UpdateSprintInfo(ctx, raceID, hasSprint, sprintDate, sprintLaps)
}
