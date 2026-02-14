package subscription

import (
	"context"
	"f1-analytics/internal/models"
	"f1-analytics/internal/repisitories"
	"time"
)

type service struct {
	subscriptionRepo repisitories.SubscriptionRepository
}

// NewService создает новый экземпляр SubscriptionService
func NewService(subscriptionRepo repisitories.SubscriptionRepository) *service {
	return &service{subscriptionRepo: subscriptionRepo}
}

// Subscribe создает или обновляет подписку
func (s *service) Subscribe(ctx context.Context, userID int64, raceID *int, notify24h, notify1h, notifyLive bool) (*models.Subscription, error) {
	sub := &models.Subscription{
		UserID:     userID,
		RaceID:     raceID,
		Notify24h:  notify24h,
		Notify1h:    notify1h,
		NotifyLive:  notifyLive,
		CreatedAt:   time.Now(),
	}

	if err := s.subscriptionRepo.CreateOrUpdate(ctx, sub); err != nil {
		return nil, err
	}

	return sub, nil
}

// Unsubscribe удаляет подписку
func (s *service) Unsubscribe(ctx context.Context, userID int64, raceID *int) error {
	// Находим подписку
	subs, err := s.subscriptionRepo.FindUserSubscriptions(ctx, userID)
	if err != nil {
		return err
	}

	for _, sub := range subs {
		if (raceID == nil && sub.RaceID == nil) || (raceID != nil && sub.RaceID != nil && *raceID == *sub.RaceID) {
			// Отключаем все уведомления
			sub.Notify24h = false
			sub.Notify1h = false
			sub.NotifyLive = false
			return s.subscriptionRepo.CreateOrUpdate(ctx, sub)
		}
	}

	return nil
}

// GetUserSubscriptions получает все подписки пользователя
func (s *service) GetUserSubscriptions(ctx context.Context, userID int64) ([]*models.Subscription, error) {
	return s.subscriptionRepo.FindUserSubscriptions(ctx, userID)
}

// GetUsersForNotification получает пользователей для уведомления
func (s *service) GetUsersForNotification(ctx context.Context, raceID int, notifyType string) ([]int64, error) {
	return s.subscriptionRepo.FindUsersForNotification(ctx, raceID, notifyType)
}

// ToggleNotification переключает конкретный тип уведомления
func (s *service) ToggleNotification(ctx context.Context, userID int64, raceID *int, notifyType string) error {
	subs, err := s.subscriptionRepo.FindUserSubscriptions(ctx, userID)
	if err != nil {
		return err
	}

	var targetSub *models.Subscription
	for _, sub := range subs {
		if (raceID == nil && sub.RaceID == nil) || (raceID != nil && sub.RaceID != nil && *raceID == *sub.RaceID) {
			targetSub = sub
			break
		}
	}

	if targetSub == nil {
		// Создаем новую подписку
		targetSub = &models.Subscription{
			UserID:    userID,
			RaceID:    raceID,
			CreatedAt: time.Now(),
		}
	}

	// Переключаем нужный тип уведомления
	switch notifyType {
	case "24h":
		targetSub.Notify24h = !targetSub.Notify24h
	case "1h":
		targetSub.Notify1h = !targetSub.Notify1h
	case "live":
		targetSub.NotifyLive = !targetSub.NotifyLive
	}

	return s.subscriptionRepo.CreateOrUpdate(ctx, targetSub)
}

