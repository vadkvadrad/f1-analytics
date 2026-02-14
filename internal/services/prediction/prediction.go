package prediction

import (
	"context"
	"errors"
	"f1-analytics/internal/models"
	"f1-analytics/internal/repisitories"
	"time"
)

type service struct {
	predictionRepo repisitories.PredictionRepository
	raceRepo       repisitories.RaceRepository
}

// NewService создает новый экземпляр PredictionService
func NewService(predictionRepo repisitories.PredictionRepository, raceRepo repisitories.RaceRepository) *service {
	return &service{
		predictionRepo: predictionRepo,
		raceRepo:       raceRepo,
	}
}

// Create создает новый прогноз
func (s *service) Create(ctx context.Context, userID int64, raceID, driverID int) (*models.Prediction, error) {
	// Проверяем, что гонка еще не началась
	if err := s.ValidatePrediction(ctx, raceID); err != nil {
		return nil, err
	}

	// Проверяем, нет ли уже прогноза
	existing, err := s.predictionRepo.FindByUserAndRace(ctx, userID, raceID)
	if err == nil && existing != nil {
		return nil, errors.New("прогноз на эту гонку уже существует")
	}

	prediction := &models.Prediction{
		UserID:    userID,
		RaceID:    raceID,
		DriverID:  driverID,
		CreatedAt: time.Now(),
	}

	if err := s.predictionRepo.Create(ctx, prediction); err != nil {
		return nil, err
	}

	return prediction, nil
}

// GetByUserAndRace получает прогноз пользователя для гонки
func (s *service) GetByUserAndRace(ctx context.Context, userID int64, raceID int) (*models.Prediction, error) {
	return s.predictionRepo.FindByUserAndRace(ctx, userID, raceID)
}

// GetAllForRace получает все прогнозы для гонки
func (s *service) GetAllForRace(ctx context.Context, raceID int) ([]*models.Prediction, error) {
	return s.predictionRepo.FindAllForRace(ctx, raceID)
}

// GetUserPredictions получает прогнозы пользователя
func (s *service) GetUserPredictions(ctx context.Context, userID int64, limit int) ([]*models.PredictionWithRace, error) {
	return s.predictionRepo.FindUserPredictions(ctx, userID, limit)
}

// ValidatePrediction проверяет, что гонка еще не началась
func (s *service) ValidatePrediction(ctx context.Context, raceID int) error {
	race, err := s.raceRepo.FindByID(ctx, raceID)
	if err != nil {
		return err
	}

	// Проверяем статус гонки
	if race.Status != "Scheduled" {
		return errors.New("нельзя делать прогноз на гонку, которая уже началась или завершена")
	}

	// Проверяем дату гонки
	if race.Date.Before(time.Now()) {
		return errors.New("нельзя делать прогноз на гонку, которая уже началась")
	}

	return nil
}

