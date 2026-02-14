package user

import (
	"context"
	"f1-analytics/internal/models"

	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

// NewRepository создает новый экземпляр UserRepository
func NewRepository(db *gorm.DB) *repository {
	return &repository{db: db}
}

// Create создает нового пользователя
func (r *repository) Create(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// FindByChatID находит пользователя по Telegram Chat ID
func (r *repository) FindByChatID(ctx context.Context, chatID int64) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).Where("telegram_chat_id = ?", chatID).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, err
		}
		return nil, err
	}
	return &user, nil
}

// Update обновляет данные пользователя
func (r *repository) Update(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

// SetSubscription устанавливает статус подписки пользователя
func (r *repository) SetSubscription(ctx context.Context, chatID int64, subscribed bool) error {
	return r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("telegram_chat_id = ?", chatID).
		Update("is_subscribed", subscribed).Error
}

// SetFavoriteDriver устанавливает любимого пилота
func (r *repository) SetFavoriteDriver(ctx context.Context, chatID int64, driverID int) error {
	return r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("telegram_chat_id = ?", chatID).
		Update("favorite_driver_id", driverID).Error
}

// SetFavoriteTeam устанавливает любимую команду
func (r *repository) SetFavoriteTeam(ctx context.Context, chatID int64, teamID int) error {
	return r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("telegram_chat_id = ?", chatID).
		Update("favorite_team_id", teamID).Error
}
