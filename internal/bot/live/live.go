package live

import (
	"context"
	"f1-analytics/internal/api/openf1"
	"f1-analytics/internal/models"
	"f1-analytics/internal/services"
	"log"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type LiveManager struct {
	api       *tgbotapi.BotAPI
	services  *services.Services
	openF1    *openf1.Client
	sessions  map[int64]*LiveSession
	mu        sync.RWMutex
}

type LiveSession struct {
	ChatID      int64
	MessageID    int
	RaceID      int
	SessionKey  int
	Context     context.Context
	Cancel      context.CancelFunc
	LastUpdate  time.Time
}

// NewLiveManager создает новый менеджер live-сессий
func NewLiveManager(api *tgbotapi.BotAPI, svc *services.Services) *LiveManager {
	return &LiveManager{
		api:      api,
		services: svc,
		openF1:   openf1.NewClient(),
		sessions: make(map[int64]*LiveSession),
	}
}

// StartLiveSession запускает live-сессию для пользователя
func (lm *LiveManager) StartLiveSession(ctx context.Context, chatID int64, messageID, raceID int) error {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	// Останавливаем предыдущую сессию, если есть
	if oldSession, ok := lm.sessions[chatID]; ok {
		oldSession.Cancel()
		delete(lm.sessions, chatID)
	}

	// Создаем новую сессию
	sessionCtx, cancel := context.WithCancel(ctx)
	session := &LiveSession{
		ChatID:     chatID,
		MessageID:  messageID,
		RaceID:     raceID,
		Context:    sessionCtx,
		Cancel:     cancel,
		LastUpdate: time.Now(),
	}

	lm.sessions[chatID] = session

	// Запускаем горутину для обновлений
	go lm.updateLoop(session)

	return nil
}

// StopLiveSession останавливает live-сессию
func (lm *LiveManager) StopLiveSession(chatID int64) {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	if session, ok := lm.sessions[chatID]; ok {
		session.Cancel()
		delete(lm.sessions, chatID)
	}
}

// updateLoop обновляет live-данные в цикле
func (lm *LiveManager) updateLoop(session *LiveSession) {
	ticker := time.NewTicker(15 * time.Second) // Обновление каждые 15 секунд
	defer ticker.Stop()

	for {
		select {
		case <-session.Context.Done():
			return
		case <-ticker.C:
			lm.updateLiveData(session)
		}
	}
}

// updateLiveData обновляет данные live-сессии
func (lm *LiveManager) updateLiveData(session *LiveSession) {
	// Получаем позиции из OpenF1
	positions, err := lm.openF1.GetPositions(session.SessionKey)
	if err != nil {
		log.Printf("Ошибка получения позиций: %v", err)
		return
	}

	// Получаем гонку
	race, err := lm.services.Race.GetByID(session.Context, session.RaceID)
	if err != nil {
		return
	}

	// Преобразуем позиции в результаты
	var results []*models.RaceResult
	driverNames := make(map[int]string)

	for _, pos := range positions {
		// Находим пилота по номеру (нужно добавить метод в сервис)
		// Пока используем упрощенную версию
		driverID := pos.DriverNumber // Упрощение - в реальности нужен маппинг
		
		result := &models.RaceResult{
			Position: int16(pos.Position),
			DriverID: &driverID,
			SessionType: "grand_prix",
		}
		results = append(results, result)
	}

	// Формируем сообщение
	msg := formatLiveMessage(race, results, driverNames, 0, 0)

	// Обновляем сообщение в Telegram
	editMsg := tgbotapi.NewEditMessageText(session.ChatID, session.MessageID, msg)
	// TODO: Добавить клавиатуру
	lm.api.Send(editMsg)

	session.LastUpdate = time.Now()
}

func formatLiveMessage(race *models.Race, results []*models.RaceResult, driverNames map[int]string, lap, totalLaps int) string {
	// Используем функцию из messages
	// Упрощенная версия
	return "⚡ Live обновление..."
}

