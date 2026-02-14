package prediction

import (
	"context"
	"f1-analytics/internal/models"

	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

// NewRepository создает новый экземпляр PredictionRepository
func NewRepository(db *gorm.DB) *repository {
	return &repository{db: db}
}

// Create создает новый прогноз
func (r *repository) Create(ctx context.Context, pred *models.Prediction) error {
	return r.db.WithContext(ctx).Create(pred).Error
}

// FindByUserAndRace находит прогноз пользователя для конкретной гонки
func (r *repository) FindByUserAndRace(ctx context.Context, userID int64, raceID int) (*models.Prediction, error) {
	var pred models.Prediction
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND race_id = ?", userID, raceID).
		First(&pred).Error
	if err != nil {
		return nil, err
	}
	return &pred, nil
}

// FindAllForRace находит все прогнозы для гонки
func (r *repository) FindAllForRace(ctx context.Context, raceID int) ([]*models.Prediction, error) {
	var predictions []*models.Prediction
	err := r.db.WithContext(ctx).
		Where("race_id = ?", raceID).
		Find(&predictions).Error
	return predictions, err
}

// FindUserPredictions находит прогнозы пользователя с информацией о гонках
func (r *repository) FindUserPredictions(ctx context.Context, userID int64, limit int) ([]*models.PredictionWithRace, error) {
	var predictions []*models.Prediction
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&predictions).Error
	if err != nil {
		return nil, err
	}

	result := make([]*models.PredictionWithRace, 0, len(predictions))
	for _, pred := range predictions {
		var race models.Race
		if err := r.db.WithContext(ctx).First(&race, pred.RaceID).Error; err == nil {
			result = append(result, &models.PredictionWithRace{
				Prediction: *pred,
				Race:       &race,
			})
		}
	}

	return result, nil
}
