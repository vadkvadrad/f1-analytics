package qualifyingresult

import (
	"context"
	"f1-analytics/internal/models"

	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

// NewRepository создает новый экземпляр QualifyingResultRepository
func NewRepository(db *gorm.DB) *repository {
	return &repository{db: db}
}

// CreateOrUpdate создает или обновляет результат квалификации
func (r *repository) CreateOrUpdate(ctx context.Context, result *models.QualifyingResult) error {
	return r.db.WithContext(ctx).
		Where("qualifying_id = ? AND position = ?", result.QualifyingID, result.Position).
		Assign(*result).
		FirstOrCreate(result).Error
}

// FindBySessionID находит все результаты квалификационной сессии
func (r *repository) FindBySessionID(ctx context.Context, sessionID int64) ([]*models.QualifyingResult, error) {
	var results []*models.QualifyingResult
	err := r.db.WithContext(ctx).
		Where("qualifying_id = ?", sessionID).
		Order("position ASC").
		Find(&results).Error
	return results, err
}

// FindTopNBySession находит топ-N результатов квалификационной сессии
func (r *repository) FindTopNBySession(ctx context.Context, sessionID int64, n int) ([]*models.QualifyingResult, error) {
	var results []*models.QualifyingResult
	err := r.db.WithContext(ctx).
		Where("qualifying_id = ?", sessionID).
		Order("position ASC").
		Limit(n).
		Find(&results).Error
	return results, err
}

// FindPolePosition находит поул-позицию для гонки и типа сессии
func (r *repository) FindPolePosition(ctx context.Context, raceID int, sessionType string) (*models.QualifyingResult, error) {
	var result models.QualifyingResult
	err := r.db.WithContext(ctx).
		Joins("INNER JOIN qualifying_sessions ON qualifying_sessions.id = qualifying_results.qualifying_id").
		Where("qualifying_sessions.race_id = ? AND qualifying_sessions.session_type = ? AND qualifying_results.position = ?",
			raceID, sessionType, 1).
		First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

