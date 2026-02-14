package admin

import (
	"context"
	"f1-analytics/internal/services/updater"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type AdminHandler struct {
	updater  *updater.Updater
	api      *tgbotapi.BotAPI
	adminIDs []int64 // Список ID администраторов
}

// NewAdminHandler создает новый обработчик админ-команд
func NewAdminHandler(updater *updater.Updater, api *tgbotapi.BotAPI, adminIDs []int64) *AdminHandler {
	return &AdminHandler{
		updater:  updater,
		api:      api,
		adminIDs: adminIDs,
	}
}

// IsAdmin проверяет, является ли пользователь администратором
func (h *AdminHandler) IsAdmin(userID int64) bool {
	for _, adminID := range h.adminIDs {
		if adminID == userID {
			return true
		}
	}
	return false
}

// HandleCommand обрабатывает админ-команды
func (h *AdminHandler) HandleCommand(ctx context.Context, update tgbotapi.Update) {
	if !h.IsAdmin(update.Message.From.ID) {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "У вас нет прав администратора")
		h.api.Send(msg)
		return
	}

	command := update.Message.Command()
	args := update.Message.CommandArguments()

	switch command {
	case "admin_update_full":
		h.handleUpdateFull(ctx, update.Message.Chat.ID)
	case "admin_update_schedule":
		h.handleUpdateSchedule(ctx, update.Message.Chat.ID)
	case "admin_update_drivers":
		h.handleUpdateDrivers(ctx, update.Message.Chat.ID)
	case "admin_update_standings":
		h.handleUpdateStandings(ctx, update.Message.Chat.ID)
	case "admin_force_race":
		h.handleForceRace(ctx, update.Message.Chat.ID, args)
	case "admin_update_race_results":
		h.handleUpdateRaceResults(ctx, update.Message.Chat.ID, args)
	default:
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Неизвестная команда")
		h.api.Send(msg)
	}
}

// handleUpdateFull выполняет полное обновление всех данных
func (h *AdminHandler) handleUpdateFull(ctx context.Context, chatID int64) {
	msg := tgbotapi.NewMessage(chatID, "🔄 Начинаю полное обновление данных...")
	sentMsg, _ := h.api.Send(msg)

	// Обновление сезонов
	if err := h.updater.UpdateSeasons(ctx); err != nil {
		editMsg := tgbotapi.NewEditMessageText(chatID, sentMsg.MessageID, "❌ Ошибка обновления сезонов: "+err.Error())
		h.api.Send(editMsg)
		return
	}

	// Обновление гонок и трасс
	// API-Sports Free plan имеет доступ только к сезонам 2022-2024
	// Используем последний доступный сезон (2024)
	seasonID := 2024
	if err := h.updater.UpdateRacesAndCircuits(ctx, seasonID); err != nil {
		editMsg := tgbotapi.NewEditMessageText(chatID, sentMsg.MessageID, "❌ Ошибка обновления гонок: "+err.Error())
		h.api.Send(editMsg)
		return
	}

	// Обновление пилотов и команд (используем тот же seasonID)
	if err := h.updater.UpdateDriversAndTeams(ctx, seasonID); err != nil {
		editMsg := tgbotapi.NewEditMessageText(chatID, sentMsg.MessageID, "❌ Ошибка обновления пилотов: "+err.Error())
		h.api.Send(editMsg)
		return
	}

	// Обновление стендингов (используем тот же seasonID)
	if err := h.updater.UpdateStandings(ctx, seasonID); err != nil {
		editMsg := tgbotapi.NewEditMessageText(chatID, sentMsg.MessageID, "❌ Ошибка обновления стендингов: "+err.Error())
		h.api.Send(editMsg)
		return
	}

	editMsg := tgbotapi.NewEditMessageText(chatID, sentMsg.MessageID, "✅ Полное обновление завершено успешно!")
	h.api.Send(editMsg)
}

// handleUpdateSchedule обновляет только расписание
func (h *AdminHandler) handleUpdateSchedule(ctx context.Context, chatID int64) {
	msg := tgbotapi.NewMessage(chatID, "🔄 Обновление расписания...")
	sentMsg, _ := h.api.Send(msg)

	if err := h.updater.UpdateRacesAndCircuits(ctx, 2026); err != nil {
		editMsg := tgbotapi.NewEditMessageText(chatID, sentMsg.MessageID, "❌ Ошибка: "+err.Error())
		h.api.Send(editMsg)
		return
	}

	editMsg := tgbotapi.NewEditMessageText(chatID, sentMsg.MessageID, "✅ Расписание обновлено")
	h.api.Send(editMsg)
}

// handleUpdateDrivers обновляет пилотов и команды
func (h *AdminHandler) handleUpdateDrivers(ctx context.Context, chatID int64) {
	msg := tgbotapi.NewMessage(chatID, "🔄 Обновление пилотов и команд...")
	sentMsg, _ := h.api.Send(msg)

	if err := h.updater.UpdateDriversAndTeams(ctx, 2026); err != nil {
		editMsg := tgbotapi.NewEditMessageText(chatID, sentMsg.MessageID, "❌ Ошибка: "+err.Error())
		h.api.Send(editMsg)
		return
	}

	editMsg := tgbotapi.NewEditMessageText(chatID, sentMsg.MessageID, "✅ Пилоты и команды обновлены")
	h.api.Send(editMsg)
}

// handleUpdateStandings обновляет стендинги
func (h *AdminHandler) handleUpdateStandings(ctx context.Context, chatID int64) {
	msg := tgbotapi.NewMessage(chatID, "🔄 Обновление стендингов...")
	sentMsg, _ := h.api.Send(msg)

	if err := h.updater.UpdateStandings(ctx, 2026); err != nil {
		editMsg := tgbotapi.NewEditMessageText(chatID, sentMsg.MessageID, "❌ Ошибка: "+err.Error())
		h.api.Send(editMsg)
		return
	}

	editMsg := tgbotapi.NewEditMessageText(chatID, sentMsg.MessageID, "✅ Стендинги обновлены")
	h.api.Send(editMsg)
}

// handleForceRace принудительно обновляет конкретную гонку
func (h *AdminHandler) handleForceRace(ctx context.Context, chatID int64, args string) {
	if args == "" {
		msg := tgbotapi.NewMessage(chatID, "Использование: /admin_force_race <race_id>")
		h.api.Send(msg)
		return
	}

	raceID, err := strconv.Atoi(strings.TrimSpace(args))
	if err != nil {
		msg := tgbotapi.NewMessage(chatID, "Неверный ID гонки")
		h.api.Send(msg)
		return
	}

	msg := tgbotapi.NewMessage(chatID, "🔄 Обновление гонки...")
	sentMsg, _ := h.api.Send(msg)

	// Обновляем результаты основной гонки
	if err := h.updater.UpdateRaceResults(ctx, raceID, "grand_prix"); err != nil {
		editMsg := tgbotapi.NewEditMessageText(chatID, sentMsg.MessageID, "❌ Ошибка: "+err.Error())
		h.api.Send(editMsg)
		return
	}

	// Обновляем результаты спринта, если есть
	if err := h.updater.UpdateRaceResults(ctx, raceID, "sprint"); err != nil {
		// Игнорируем ошибку, если спринта нет
	}

	// Обновляем квалификацию
	if err := h.updater.UpdateQualifyingResults(ctx, raceID); err != nil {
		// Игнорируем ошибку, если квалификации нет
	}

	editMsg := tgbotapi.NewEditMessageText(chatID, sentMsg.MessageID, "✅ Гонка обновлена")
	h.api.Send(editMsg)
}

// handleUpdateRaceResults обновляет результаты гонки
func (h *AdminHandler) handleUpdateRaceResults(ctx context.Context, chatID int64, args string) {
	parts := strings.Fields(args)
	if len(parts) < 2 {
		msg := tgbotapi.NewMessage(chatID, "Использование: /admin_update_race_results <race_id> <session_type>\nТипы: grand_prix, sprint")
		h.api.Send(msg)
		return
	}

	raceID, err := strconv.Atoi(parts[0])
	if err != nil {
		msg := tgbotapi.NewMessage(chatID, "Неверный ID гонки")
		h.api.Send(msg)
		return
	}

	sessionType := parts[1]

	msg := tgbotapi.NewMessage(chatID, "🔄 Обновление результатов...")
	sentMsg, _ := h.api.Send(msg)

	if err := h.updater.UpdateRaceResults(ctx, raceID, sessionType); err != nil {
		editMsg := tgbotapi.NewEditMessageText(chatID, sentMsg.MessageID, "❌ Ошибка: "+err.Error())
		h.api.Send(editMsg)
		return
	}

	editMsg := tgbotapi.NewEditMessageText(chatID, sentMsg.MessageID, "✅ Результаты обновлены")
	h.api.Send(editMsg)
}
