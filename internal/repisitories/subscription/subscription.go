package subscription

import (
	"context"
	"f1-analytics/internal/models"

	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

// NewRepository создает новый экземпляр SubscriptionRepository
func NewRepository(db *gorm.DB) *repository {
	return &repository{db: db}
}

// CreateOrUpdate создает или обновляет подписку
func (r *repository) CreateOrUpdate(ctx context.Context, sub *models.Subscription) error {
	query := r.db.WithContext(ctx).Where("user_id = ?", sub.UserID)
	
	if sub.RaceID != nil {
		query = query.Where("race_id = ?", *sub.RaceID)
	} else {
		query = query.Where("race_id IS NULL")
	}
	
	return query.Assign(*sub).FirstOrCreate(sub).Error
}

// FindUsersForNotification находит пользователей, которым нужно отправить уведомление
func (r *repository) FindUsersForNotification(ctx context.Context, raceID int, notifyType string) ([]int64, error) {
	var userIDs []int64
	
	query := r.db.WithContext(ctx).
		Model(&models.Subscription{}).
		Joins("INNER JOIN users ON users.telegram_chat_id = subscriptions.user_id").
		Where("users.is_subscribed = ?", true)
	
	// Проверяем тип уведомления
	switch notifyType {
	case "24h":
		query = query.Where("notify_24h = ?", true)
	case "1h":
		query = query.Where("notify_1h = ?", true)
	case "live":
		query = query.Where("notify_live = ?", true)
	}
	
	// Подписки могут быть глобальными (race_id IS NULL) или для конкретной гонки
	err := query.Where("(race_id = ? OR race_id IS NULL)", raceID).
		Pluck("subscriptions.user_id", &userIDs).Error
	
	return userIDs, err
}

// FindUserSubscriptions находит все подписки пользователя
func (r *repository) FindUserSubscriptions(ctx context.Context, userID int64) ([]*models.Subscription, error) {
	var subscriptions []*models.Subscription
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Find(&subscriptions).Error
	return subscriptions, err
}

