package bot

import (
	"context"
	"f1-analytics/internal/bot/admin"
	"f1-analytics/internal/bot/handlers"
	"f1-analytics/internal/services"
	"f1-analytics/internal/services/updater"
	"log"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gorm.io/gorm"
)

type Bot struct {
	api          *tgbotapi.BotAPI
	services     *services.Services
	handler      *handlers.Handler
	adminHandler *admin.AdminHandler
	sessions     map[int64]*Session
}

type Session struct {
	UserID            int64
	MainMenuMessageID int
	CurrentRaceID     *int
	LiveContext       context.Context
	LiveCancel        context.CancelFunc
	LastUpdate        time.Time
}

// NewBot создает новый экземпляр бота
func NewBot(token string, svc *services.Services, apiSportsKey string, adminIDs []int64, db *gorm.DB) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}

	updater := updater.NewUpdater(apiSportsKey, svc, db)

	bot := &Bot{
		api:          api,
		services:     svc,
		handler:      handlers.NewHandler(api, svc),
		adminHandler: admin.NewAdminHandler(updater, api, adminIDs),
		sessions:     make(map[int64]*Session),
	}

	log.Printf("Авторизован как %s", api.Self.UserName)
	return bot, nil
}

// Start запускает бота
func (b *Bot) Start(ctx context.Context) error {
	// Удаляем webhook, если он установлен (для работы через long polling)
	if _, err := b.api.Request(tgbotapi.DeleteWebhookConfig{DropPendingUpdates: true}); err != nil {
		log.Printf("Предупреждение: не удалось удалить webhook (возможно, он не установлен): %v", err)
	} else {
		log.Println("Webhook удален, переключаемся на long polling")
	}

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case update := <-updates:
			go b.handleUpdate(context.Background(), update)
		}
	}
}

// handleUpdate обрабатывает обновление
func (b *Bot) handleUpdate(ctx context.Context, update tgbotapi.Update) {
	if update.Message != nil {
		// Проверяем админ-команды
		if update.Message.IsCommand() && strings.HasPrefix(update.Message.Command(), "admin_") {
			b.adminHandler.HandleCommand(ctx, update)
			return
		}
		b.handler.HandleMessage(ctx, update)
	} else if update.CallbackQuery != nil {
		b.handler.HandleCallback(ctx, update)
	}
}

// getOrCreateSession получает или создает сессию пользователя
func (b *Bot) getOrCreateSession(chatID int64) *Session {
	if session, ok := b.sessions[chatID]; ok {
		session.LastUpdate = time.Now()
		return session
	}

	session := &Session{
		UserID:     chatID,
		LastUpdate: time.Now(),
	}
	b.sessions[chatID] = session
	return session
}
