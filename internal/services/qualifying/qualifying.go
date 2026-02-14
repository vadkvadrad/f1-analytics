package qualifying

import (
	"context"
	"f1-analytics/internal/models"
	"f1-analytics/internal/repisitories"
)

type service struct {
	qualifyingRepo repisitories.QualifyingRepository
}

// NewService создает новый экземпляр QualifyingService
func NewService(qualifyingRepo repisitories.QualifyingRepository) *service {
	return &service{qualifyingRepo: qualifyingRepo}
}

// CreateSession создает новую квалификационную сессию
func (s *service) CreateSession(ctx context.Context, session *models.QualifyingSession) (*models.QualifyingSession, error) {
	if err := s.qualifyingRepo.CreateSession(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

// GetByRaceAndType получает сессию по гонке и типу
func (s *service) GetByRaceAndType(ctx context.Context, raceID int, sessionType string) (*models.QualifyingSession, error) {
	return s.qualifyingRepo.FindByRaceAndType(ctx, raceID, sessionType)
}

// GetAllForRace получает все сессии для гонки
func (s *service) GetAllForRace(ctx context.Context, raceID int) ([]*models.QualifyingSession, error) {
	return s.qualifyingRepo.FindAllForRace(ctx, raceID)
}

// GetLatestForRace получает последнюю квалификацию для гонки
func (s *service) GetLatestForRace(ctx context.Context, raceID int) (*models.QualifyingSession, error) {
	return s.qualifyingRepo.FindLatestForRace(ctx, raceID)
}

