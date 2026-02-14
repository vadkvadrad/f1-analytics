package qualifyingresult

import (
	"context"
	"f1-analytics/internal/models"
	"f1-analytics/internal/repisitories"
)

type service struct {
	resultRepo repisitories.QualifyingResultRepository
}

// NewService создает новый экземпляр QualifyingResultService
func NewService(resultRepo repisitories.QualifyingResultRepository) *service {
	return &service{resultRepo: resultRepo}
}

// SaveResult сохраняет результат квалификации
func (s *service) SaveResult(ctx context.Context, result *models.QualifyingResult) error {
	return s.resultRepo.CreateOrUpdate(ctx, result)
}

// GetBySessionID получает все результаты сессии
func (s *service) GetBySessionID(ctx context.Context, sessionID int64) ([]*models.QualifyingResult, error) {
	return s.resultRepo.FindBySessionID(ctx, sessionID)
}

// GetTopNBySession получает топ-N результатов сессии
func (s *service) GetTopNBySession(ctx context.Context, sessionID int64, n int) ([]*models.QualifyingResult, error) {
	return s.resultRepo.FindTopNBySession(ctx, sessionID, n)
}

// GetPolePosition получает поул-позицию
func (s *service) GetPolePosition(ctx context.Context, raceID int, sessionType string) (*models.QualifyingResult, error) {
	return s.resultRepo.FindPolePosition(ctx, raceID, sessionType)
}

// SaveResults сохраняет несколько результатов
func (s *service) SaveResults(ctx context.Context, results []*models.QualifyingResult) error {
	for _, result := range results {
		if err := s.resultRepo.CreateOrUpdate(ctx, result); err != nil {
			return err
		}
	}
	return nil
}

