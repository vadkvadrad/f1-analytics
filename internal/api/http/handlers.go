package http

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"f1-analytics/internal/models"
	"f1-analytics/internal/services"
	"f1-analytics/internal/services/updater"
)

// LogBuffer хранит логи обновления
type LogBuffer struct {
	mu    sync.RWMutex
	logs  []LogEntry
	maxSize int
}

type LogEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Message   string    `json:"message"`
}

// NewLogBuffer создает новый буфер логов
func NewLogBuffer(maxSize int) *LogBuffer {
	return &LogBuffer{
		logs:    make([]LogEntry, 0, maxSize),
		maxSize: maxSize,
	}
}

// Add добавляет запись в буфер
func (lb *LogBuffer) Add(message string) {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	entry := LogEntry{
		Timestamp: time.Now(),
		Message:   message,
	}

	lb.logs = append(lb.logs, entry)
	
	// Ограничиваем размер буфера
	if len(lb.logs) > lb.maxSize {
		lb.logs = lb.logs[len(lb.logs)-lb.maxSize:]
	}
}

// GetLogs возвращает все логи
func (lb *LogBuffer) GetLogs() []LogEntry {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	// Возвращаем копию
	logs := make([]LogEntry, len(lb.logs))
	copy(logs, lb.logs)
	return logs
}

// Clear очищает буфер
func (lb *LogBuffer) Clear() {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	lb.logs = lb.logs[:0]
}

// Logger обертка для стандартного логгера, которая пишет в буфер
type Logger struct {
	buffer *LogBuffer
	prefix string
}

func (l *Logger) Write(p []byte) (n int, err error) {
	message := string(p)
	if l.prefix != "" {
		message = fmt.Sprintf("[%s] %s", l.prefix, message)
	}
	l.buffer.Add(message)
	// Также пишем в стандартный лог
	return log.Writer().Write(p)
}

// Handlers содержит обработчики HTTP запросов
type Handlers struct {
	updater  *updater.Updater
	buffer   *LogBuffer
	logger   *Logger
	services *services.Services
}

// NewHandlers создает новые обработчики
func NewHandlers(updater *updater.Updater) *Handlers {
	buffer := NewLogBuffer(1000) // Храним последние 1000 записей
	logger := &Logger{
		buffer: buffer,
		prefix: "UPDATE",
	}

	return &Handlers{
		updater:  updater,
		buffer:   buffer,
		logger:   logger,
		services: updater.GetServices(),
	}
}

// UpdateFull запускает полное обновление данных
func (h *Handlers) UpdateFull(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Очищаем старые логи
	h.buffer.Clear()

	// Запускаем обновление в горутине
	go func() {
		ctx := context.Background()
		h.buffer.Add("🚀 Запуск полного обновления данных...")

		// Обновление сезонов
		h.buffer.Add("📅 Обновление сезонов...")
		if err := h.updater.UpdateSeasons(ctx); err != nil {
			h.buffer.Add(fmt.Sprintf("❌ Ошибка обновления сезонов: %v", err))
		} else {
			h.buffer.Add("✅ Сезоны обновлены")
		}

		// Используем текущий год как последний доступный сезон
		latestSeasonID := time.Now().Year()
		h.buffer.Add(fmt.Sprintf("📅 Используем сезон: %d", latestSeasonID))

		// Обновление гонок и трасс для последнего доступного сезона
		h.buffer.Add(fmt.Sprintf("🏁 Обновление гонок и трасс для сезона %d...", latestSeasonID))
		if err := h.updater.UpdateRacesAndCircuits(ctx, latestSeasonID); err != nil {
			h.buffer.Add(fmt.Sprintf("❌ Ошибка обновления гонок для сезона %d: %v", latestSeasonID, err))
		} else {
			h.buffer.Add(fmt.Sprintf("✅ Гонки и трассы для сезона %d обновлены", latestSeasonID))
		}

		// Обновление пилотов и команд для последнего доступного сезона
		h.buffer.Add(fmt.Sprintf("👥 Обновление пилотов и команд для сезона %d...", latestSeasonID))
		if err := h.updater.UpdateDriversAndTeams(ctx, latestSeasonID); err != nil {
			h.buffer.Add(fmt.Sprintf("❌ Ошибка обновления пилотов и команд для сезона %d: %v", latestSeasonID, err))
		} else {
			h.buffer.Add(fmt.Sprintf("✅ Пилоты и команды для сезона %d обновлены", latestSeasonID))
		}

		// Обновление стендингов для последнего доступного сезона
		h.buffer.Add(fmt.Sprintf("📊 Обновление стендингов для сезона %d...", latestSeasonID))
		if err := h.updater.UpdateStandings(ctx, latestSeasonID); err != nil {
			h.buffer.Add(fmt.Sprintf("❌ Ошибка обновления стендингов для сезона %d: %v", latestSeasonID, err))
		} else {
			h.buffer.Add(fmt.Sprintf("✅ Стендинги для сезона %d обновлены", latestSeasonID))
		}

		// Обновление результатов завершенных гонок для последнего доступного сезона
		h.buffer.Add("🏁 Обновление результатов гонок...")
		races, err := h.updater.GetServices().Race.GetAllForSeason(ctx, latestSeasonID)
		if err == nil {
			updatedCount := 0
			for _, race := range races {
				if race.Status == "Completed" {
					// Обновляем результаты основной гонки
					if err := h.updater.UpdateRaceResults(ctx, race.ID, "grand_prix"); err != nil {
						log.Printf("Ошибка обновления результатов гонки %d: %v", race.ID, err)
					} else {
						updatedCount++
					}
					// Обновляем результаты спринта, если есть
					if race.HasSprint {
						if err := h.updater.UpdateRaceResults(ctx, race.ID, "sprint"); err != nil {
							log.Printf("Ошибка обновления результатов спринта для гонки %d: %v", race.ID, err)
						}
					}
				}
			}
			h.buffer.Add(fmt.Sprintf("✅ Обновлено результатов для %d гонок", updatedCount))
		} else {
			h.buffer.Add(fmt.Sprintf("⚠️ Не удалось получить список гонок для обновления результатов: %v", err))
		}

		h.buffer.Add("✨ Полное обновление завершено")
	}()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "started",
		"message": "Обновление запущено",
	})
}

// GetLogs возвращает логи обновления
func (h *Handlers) GetLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	logs := h.buffer.GetLogs()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"logs":  logs,
		"count": len(logs),
	})
}

// GetStatus возвращает статус обновления
func (h *Handlers) GetStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	logs := h.buffer.GetLogs()
	status := "idle"
	if len(logs) > 0 {
		lastLog := logs[len(logs)-1]
		if contains(lastLog.Message, "🚀") {
			status = "running"
		} else if contains(lastLog.Message, "✨") {
			status = "completed"
		} else if contains(lastLog.Message, "❌") {
			status = "error"
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  status,
		"logs_count": len(logs),
		"last_log": func() interface{} {
			if len(logs) > 0 {
				return logs[len(logs)-1]
			}
			return nil
		}(),
	})
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || (len(s) > len(substr) && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Data handlers - получение данных из БД

// GetSeasons возвращает все сезоны
func (h *Handlers) GetSeasons(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	
	// Получаем сезоны напрямую из БД через updater
	var seasons []models.Season
	err := h.updater.GetDB().WithContext(ctx).Find(&seasons).Error
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка получения сезонов: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  seasons,
		"count": len(seasons),
	})
}

// GetRaces возвращает все гонки
func (h *Handlers) GetRaces(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	seasonID := r.URL.Query().Get("season_id")
	
	var races []models.Race
	query := h.updater.GetDB().WithContext(ctx)
	if seasonID != "" {
		query = query.Where("season_id = ?", seasonID)
	}
	err := query.Find(&races).Error
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка получения гонок: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  races,
		"count": len(races),
	})
}

// GetCircuits возвращает все трассы
func (h *Handlers) GetCircuits(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	var circuits []models.Circuit
	err := h.updater.GetDB().WithContext(ctx).Find(&circuits).Error
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка получения трасс: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  circuits,
		"count": len(circuits),
	})
}

// GetDrivers возвращает всех пилотов
func (h *Handlers) GetDrivers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	seasonID := r.URL.Query().Get("season_id")
	
	var drivers []models.Driver
	if seasonID != "" {
		seasonIDInt, err := strconv.Atoi(seasonID)
		if err == nil {
			driversList, err := h.services.Driver.GetActiveForSeason(ctx, seasonIDInt)
			if err == nil {
				// Преобразуем []*models.Driver в []models.Driver
				drivers = make([]models.Driver, len(driversList))
				for i, d := range driversList {
					drivers[i] = *d
				}
			}
		}
	}
	
	if len(drivers) == 0 {
		err := h.updater.GetDB().WithContext(ctx).Find(&drivers).Error
		if err != nil {
			http.Error(w, fmt.Sprintf("Ошибка получения пилотов: %v", err), http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  drivers,
		"count": len(drivers),
	})
}

// GetTeams возвращает все команды
func (h *Handlers) GetTeams(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	seasonID := r.URL.Query().Get("season_id")
	
	var teams []models.Team
	if seasonID != "" {
		seasonIDInt, err := strconv.Atoi(seasonID)
		if err == nil {
			teamsList, err := h.services.Team.GetActiveForSeason(ctx, seasonIDInt)
			if err == nil {
				// Преобразуем []*models.Team в []models.Team
				teams = make([]models.Team, len(teamsList))
				for i, t := range teamsList {
					teams[i] = *t
				}
			}
		}
	}
	
	if len(teams) == 0 {
		err := h.updater.GetDB().WithContext(ctx).Find(&teams).Error
		if err != nil {
			http.Error(w, fmt.Sprintf("Ошибка получения команд: %v", err), http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  teams,
		"count": len(teams),
	})
}

// GetRaceResults возвращает результаты гонок
func (h *Handlers) GetRaceResults(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	raceID := r.URL.Query().Get("race_id")
	
	var results []models.RaceResult
	query := h.updater.GetDB().WithContext(ctx)
	if raceID != "" {
		query = query.Where("race_id = ?", raceID)
	}
	err := query.Find(&results).Error
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка получения результатов: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  results,
		"count": len(results),
	})
}

// GetDriverStandings возвращает стендинги пилотов
func (h *Handlers) GetDriverStandings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	seasonID := r.URL.Query().Get("season_id")
	
	var standings []models.DriverStanding
	query := h.updater.GetDB().WithContext(ctx)
	if seasonID != "" {
		query = query.Where("season_id = ?", seasonID)
	}
	err := query.Order("position ASC").Find(&standings).Error
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка получения стендингов пилотов: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  standings,
		"count": len(standings),
	})
}

// GetConstructorStandings возвращает стендинги команд
func (h *Handlers) GetConstructorStandings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	seasonID := r.URL.Query().Get("season_id")
	
	var standings []models.ConstructorStanding
	query := h.updater.GetDB().WithContext(ctx)
	if seasonID != "" {
		query = query.Where("season_id = ?", seasonID)
	}
	err := query.Order("position ASC").Find(&standings).Error
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка получения стендингов команд: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  standings,
		"count": len(standings),
	})
}

// GetUsers возвращает всех пользователей
func (h *Handlers) GetUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	var users []models.User
	err := h.updater.GetDB().WithContext(ctx).Find(&users).Error
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка получения пользователей: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  users,
		"count": len(users),
	})
}

// GetPredictions возвращает все прогнозы
func (h *Handlers) GetPredictions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	raceID := r.URL.Query().Get("race_id")
	userID := r.URL.Query().Get("user_id")
	
	var predictions []models.Prediction
	query := h.updater.GetDB().WithContext(ctx)
	if raceID != "" {
		query = query.Where("race_id = ?", raceID)
	}
	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}
	err := query.Find(&predictions).Error
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка получения прогнозов: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  predictions,
		"count": len(predictions),
	})
}

// GetSubscriptions возвращает все подписки
func (h *Handlers) GetSubscriptions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	userID := r.URL.Query().Get("user_id")
	
	var subscriptions []models.Subscription
	query := h.updater.GetDB().WithContext(ctx)
	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}
	err := query.Find(&subscriptions).Error
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка получения подписок: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  subscriptions,
		"count": len(subscriptions),
	})
}

// GetQualifyingSessions возвращает все квалификационные сессии
func (h *Handlers) GetQualifyingSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	raceID := r.URL.Query().Get("race_id")
	
	var sessions []models.QualifyingSession
	query := h.updater.GetDB().WithContext(ctx)
	if raceID != "" {
		query = query.Where("race_id = ?", raceID)
	}
	err := query.Find(&sessions).Error
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка получения квалификаций: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  sessions,
		"count": len(sessions),
	})
}

// GetQualifyingResults возвращает результаты квалификаций
func (h *Handlers) GetQualifyingResults(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	sessionID := r.URL.Query().Get("session_id")
	
	var results []models.QualifyingResult
	query := h.updater.GetDB().WithContext(ctx)
	if sessionID != "" {
		query = query.Where("qualifying_id = ?", sessionID)
	}
	err := query.Find(&results).Error
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка получения результатов квалификаций: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  results,
		"count": len(results),
	})
}

// GetNotificationLogs возвращает логи уведомлений
func (h *Handlers) GetNotificationLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()
	limit := r.URL.Query().Get("limit")
	if limit == "" {
		limit = "100"
	}
	limitInt, _ := strconv.Atoi(limit)
	
	var logs []models.NotificationLog
	query := h.updater.GetDB().WithContext(ctx)
	if limitInt > 0 {
		query = query.Limit(limitInt)
	}
	err := query.Order("sent_at DESC").Find(&logs).Error
	if err != nil {
		http.Error(w, fmt.Sprintf("Ошибка получения логов: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data":  logs,
		"count": len(logs),
	})
}

