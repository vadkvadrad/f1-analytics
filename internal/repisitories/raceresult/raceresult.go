package raceresult

import (
	"context"
	"f1-analytics/internal/models"

	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

// NewRepository создает новый экземпляр RaceResultRepository
func NewRepository(db *gorm.DB) *repository {
	return &repository{db: db}
}

// CreateOrUpdate создает или обновляет результат гонки
func (r *repository) CreateOrUpdate(ctx context.Context, result *models.RaceResult) error {
	// Устанавливаем session_type по умолчанию, если не указан
	if result.SessionType == "" {
		result.SessionType = "grand_prix"
	}
	return r.db.WithContext(ctx).
		Where("race_id = ? AND position = ? AND session_type = ?", result.RaceID, result.Position, result.SessionType).
		Assign(*result).
		FirstOrCreate(result).Error
}

// FindByRaceID находит все результаты гонки
func (r *repository) FindByRaceID(ctx context.Context, raceID int) ([]*models.RaceResult, error) {
	var results []*models.RaceResult
	err := r.db.WithContext(ctx).
		Where("race_id = ?", raceID).
		Order("position ASC").
		Find(&results).Error
	return results, err
}

// FindPodium находит подиум (топ-3) основной гонки
func (r *repository) FindPodium(ctx context.Context, raceID int) ([]*models.RaceResult, error) {
	var results []*models.RaceResult
	err := r.db.WithContext(ctx).
		Where("race_id = ? AND position <= ? AND session_type = ?", raceID, 3, "grand_prix").
		Order("position ASC").
		Find(&results).Error
	return results, err
}

// FindWinner находит победителя гонки
func (r *repository) FindWinner(ctx context.Context, raceID int) (*models.RaceResult, error) {
	var result models.RaceResult
	err := r.db.WithContext(ctx).
		Where("race_id = ? AND position = ? AND session_type = ?", raceID, 1, "grand_prix").
		First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// FindSprintResults находит результаты спринта для гонки
func (r *repository) FindSprintResults(ctx context.Context, raceID int) ([]*models.RaceResult, error) {
	var results []*models.RaceResult
	err := r.db.WithContext(ctx).
		Where("race_id = ? AND session_type = ?", raceID, "sprint").
		Order("position ASC").
		Find(&results).Error
	return results, err
}

// FindSprintWinner находит победителя спринта
func (r *repository) FindSprintWinner(ctx context.Context, raceID int) (*models.RaceResult, error) {
	var result models.RaceResult
	err := r.db.WithContext(ctx).
		Where("race_id = ? AND position = ? AND session_type = ?", raceID, 1, "sprint").
		First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// FindGrandPrixResults находит результаты основной гонки (Grand Prix)
func (r *repository) FindGrandPrixResults(ctx context.Context, raceID int) ([]*models.RaceResult, error) {
	var results []*models.RaceResult
	err := r.db.WithContext(ctx).
		Where("race_id = ? AND session_type = ?", raceID, "grand_prix").
		Order("position ASC").
		Find(&results).Error
	return results, err
}
