package user

import (
	"context"
	"errors"
	"f1-analytics/internal/models"
	"f1-analytics/internal/repisitories"
	"time"

	"gorm.io/gorm"
)

type service struct {
	userRepo repisitories.UserRepository
}

// NewService создает новый экземпляр UserService
func NewService(userRepo repisitories.UserRepository) *service {
	return &service{userRepo: userRepo}
}

// GetOrCreate получает пользователя или создает нового
func (s *service) GetOrCreate(ctx context.Context, chatID int64, username, firstName, lastName *string) (*models.User, error) {
	user, err := s.userRepo.FindByChatID(ctx, chatID)
	if err == nil {
		// Пользователь существует, обновляем данные если нужно
		updated := false
		if username != nil && (user.TelegramUsername == nil || *user.TelegramUsername != *username) {
			user.TelegramUsername = username
			updated = true
		}
		if firstName != nil && (user.FirstName == nil || *user.FirstName != *firstName) {
			user.FirstName = firstName
			updated = true
		}
		if lastName != nil && (user.LastName == nil || *user.LastName != *lastName) {
			user.LastName = lastName
			updated = true
		}
		if updated {
			user.UpdatedAt = time.Now()
			if err := s.userRepo.Update(ctx, user); err != nil {
				return nil, err
			}
		}
		return user, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Создаем нового пользователя
	newUser := &models.User{
		TelegramChatID:   chatID,
		TelegramUsername: username,
		FirstName:        firstName,
		LastName:         lastName,
		LanguageCode:     "ru",
		IsSubscribed:     false,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := s.userRepo.Create(ctx, newUser); err != nil {
		return nil, err
	}

	return newUser, nil
}

// GetByChatID получает пользователя по Chat ID
func (s *service) GetByChatID(ctx context.Context, chatID int64) (*models.User, error) {
	return s.userRepo.FindByChatID(ctx, chatID)
}

// Update обновляет данные пользователя
func (s *service) Update(ctx context.Context, user *models.User) error {
	user.UpdatedAt = time.Now()
	return s.userRepo.Update(ctx, user)
}

// ToggleSubscription переключает статус подписки
func (s *service) ToggleSubscription(ctx context.Context, chatID int64) (bool, error) {
	user, err := s.userRepo.FindByChatID(ctx, chatID)
	if err != nil {
		return false, err
	}

	newStatus := !user.IsSubscribed
	if err := s.userRepo.SetSubscription(ctx, chatID, newStatus); err != nil {
		return false, err
	}

	return newStatus, nil
}

// SetFavoriteDriver устанавливает любимого пилота
func (s *service) SetFavoriteDriver(ctx context.Context, chatID int64, driverID int) error {
	return s.userRepo.SetFavoriteDriver(ctx, chatID, driverID)
}

// SetFavoriteTeam устанавливает любимую команду
func (s *service) SetFavoriteTeam(ctx context.Context, chatID int64, teamID int) error {
	return s.userRepo.SetFavoriteTeam(ctx, chatID, teamID)
}

