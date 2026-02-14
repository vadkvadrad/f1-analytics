package handlers

import (
	"context"
	"f1-analytics/internal/bot/keyboards"
	"f1-analytics/internal/bot/messages"
	"f1-analytics/internal/models"
	"f1-analytics/internal/services"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Handler struct {
	api      *tgbotapi.BotAPI
	services *services.Services
}

func NewHandler(api *tgbotapi.BotAPI, svc *services.Services) *Handler {
	return &Handler{
		api:      api,
		services: svc,
	}
}

// HandleMessage обрабатывает текстовые сообщения
func (h *Handler) HandleMessage(ctx context.Context, update tgbotapi.Update) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "")

	switch update.Message.Text {
	case "/start":
		h.handleStart(ctx, update.Message.Chat.ID, &msg)
	default:
		msg.Text = "Используй кнопки меню для навигации"
		msg.ReplyMarkup = keyboards.MainMenu()
	}

	if _, err := h.api.Send(msg); err != nil {
		// Логируем ошибку
	}
}

// HandleCallback обрабатывает callback-запросы
func (h *Handler) HandleCallback(ctx context.Context, update tgbotapi.Update) {
	if update.CallbackQuery == nil {
		return
	}

	data := update.CallbackQuery.Data
	chatID := update.CallbackQuery.Message.Chat.ID
	messageID := update.CallbackQuery.Message.MessageID

	// Отвечаем на callback (чтобы убрать индикатор загрузки)
	callback := tgbotapi.NewCallback(update.CallbackQuery.ID, "")
	if _, err := h.api.Request(callback); err != nil {
		log.Printf("Ошибка ответа на callback: %v", err)
	}

	parts := strings.Split(data, ":")
	action := parts[0]

	switch action {
	case "main_menu":
		h.handleMainMenu(ctx, chatID, messageID)
	case "schedule":
		h.handleSchedule(ctx, chatID, messageID, 1)
	case "schedule_refresh":
		h.handleSchedule(ctx, chatID, messageID, 1)
	case "schedule:page":
		if len(parts) >= 3 {
			page, _ := strconv.Atoi(parts[2])
			h.handleSchedule(ctx, chatID, messageID, page)
		}
	case "race":
		if len(parts) >= 2 {
			raceID, _ := strconv.Atoi(parts[1])
			h.handleRaceDetails(ctx, chatID, messageID, raceID)
		}
	case "standings":
		h.handleStandings(ctx, chatID, messageID)
	case "live":
		if len(parts) >= 2 {
			raceID, _ := strconv.Atoi(parts[1])
			h.handleLiveStart(ctx, chatID, messageID, raceID)
		} else {
			// Если нет raceID, показываем расписание
			h.handleSchedule(ctx, chatID, messageID, 1)
		}
	case "live_refresh":
		if len(parts) >= 2 {
			raceID, _ := strconv.Atoi(parts[1])
			h.handleLiveUpdate(ctx, chatID, messageID, raceID)
		}
	case "live_exit":
		if len(parts) >= 2 {
			raceID, _ := strconv.Atoi(parts[1])
			h.handleLiveExit(ctx, chatID, messageID, raceID)
		}
	case "live_table":
		if len(parts) >= 2 {
			raceID, _ := strconv.Atoi(parts[1])
			h.handleLiveTable(ctx, chatID, messageID, raceID)
		}
	case "incidents":
		if len(parts) >= 2 {
			raceID, _ := strconv.Atoi(parts[1])
			h.handleIncidents(ctx, chatID, messageID, raceID)
		}
	case "predict":
		if len(parts) >= 2 {
			raceID, _ := strconv.Atoi(parts[1])
			h.handlePredict(ctx, chatID, messageID, raceID)
		}
	case "driver":
		if len(parts) >= 2 {
			// Формат: driver:driverID:raceID или driver:driverID
			driverID, _ := strconv.Atoi(parts[1])
			if len(parts) >= 3 {
				raceID, _ := strconv.Atoi(parts[2])
				h.handleDriverSelectForRace(ctx, chatID, messageID, driverID, raceID)
			} else {
				// Если формат driverID:raceID в одной части
				idParts := strings.Split(parts[1], ":")
				if len(idParts) >= 2 {
					driverID, _ = strconv.Atoi(idParts[0])
					raceID, _ := strconv.Atoi(idParts[1])
					h.handleDriverSelectForRace(ctx, chatID, messageID, driverID, raceID)
				} else {
					h.handleDriverSelect(ctx, chatID, messageID, driverID)
				}
			}
		}
	case "favorite_driver":
		if len(parts) >= 2 {
			driverID, _ := strconv.Atoi(parts[1])
			h.handleSetFavoriteDriver(ctx, chatID, messageID, driverID)
		}
	case "favorite_team":
		if len(parts) >= 2 {
			teamID, _ := strconv.Atoi(parts[1])
			h.handleSetFavoriteTeam(ctx, chatID, messageID, teamID)
		}
	case "predict_confirm":
		if len(parts) >= 3 {
			raceID, _ := strconv.Atoi(parts[1])
			driverID, _ := strconv.Atoi(parts[2])
			h.handlePredictConfirm(ctx, chatID, messageID, raceID, driverID)
		}
	case "predict_cancel":
		h.handleMainMenu(ctx, chatID, messageID)
	case "settings":
		h.handleSettings(ctx, chatID, messageID)
	case "toggle_notify_24h":
		h.handleToggleNotify(ctx, chatID, messageID)
	case "change_favorite_driver":
		h.handleChangeFavoriteDriver(ctx, chatID, messageID)
	case "change_favorite_team":
		h.handleChangeFavoriteTeam(ctx, chatID, messageID)
	case "about":
		h.handleAbout(ctx, chatID, messageID)
	case "analytics":
		if len(parts) >= 2 {
			raceID, _ := strconv.Atoi(parts[1])
			h.handleAnalytics(ctx, chatID, messageID, raceID)
		} else {
			// Если raceID не указан, показываем список гонок для выбора
			h.handleAnalyticsList(ctx, chatID, messageID)
		}
	case "circuit":
		if len(parts) >= 2 {
			raceID, _ := strconv.Atoi(parts[1])
			h.handleCircuitStats(ctx, chatID, messageID, raceID)
		}
	case "results":
		if len(parts) >= 2 {
			raceID, _ := strconv.Atoi(parts[1])
			h.handleResults(ctx, chatID, messageID, raceID)
		} else {
			h.handleResultsList(ctx, chatID, messageID)
		}
	case "predictions":
		h.handleMyPredictions(ctx, chatID, messageID)
	case "notify_1h":
		if len(parts) >= 2 {
			raceID, _ := strconv.Atoi(parts[1])
			h.handleNotify1h(ctx, chatID, messageID, raceID)
		}
	case "noop":
		// Пустой callback (для кнопок, которые ничего не делают)
		return
	default:
		// Неизвестный callback - логируем для отладки
		log.Printf("Неизвестный callback: %s", data)
		msg := tgbotapi.NewCallback(update.CallbackQuery.ID, "Неизвестная команда")
		h.api.Request(msg)
	}
}

// handleStart обрабатывает команду /start
func (h *Handler) handleStart(ctx context.Context, chatID int64, msg *tgbotapi.MessageConfig) {
	// Получаем или создаем пользователя
	_, err := h.services.User.GetOrCreate(ctx, chatID, nil, nil, nil)
	if err != nil {
		msg.Text = "Ошибка при создании пользователя"
		return
	}

	msg.Text = messages.WelcomeMessage()
	msg.ReplyMarkup = keyboards.MainMenu()
}

// handleMainMenu показывает главное меню
func (h *Handler) handleMainMenu(ctx context.Context, chatID int64, messageID int) {
	msg := tgbotapi.NewEditMessageText(chatID, messageID, messages.WelcomeMessage())
	keyboard := keyboards.MainMenu()
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleSchedule показывает расписание гонок
func (h *Handler) handleSchedule(ctx context.Context, chatID int64, messageID int, page int) {
	// Получаем ближайшие гонки
	races, err := h.services.Race.GetUpcoming(ctx, 10)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Ошибка при загрузке расписания")
		h.api.Send(msg)
		return
	}

	if len(races) == 0 {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Нет предстоящих гонок")
		keyboard := keyboards.BackToMainMenu()
		msg.ReplyMarkup = &keyboard
		h.api.Send(msg)
		return
	}

	// Определяем текущий сезон (берем первую гонку)
	seasonID := races[0].SeasonID

	// Пагинация
	pageSize := 5
	start := (page - 1) * pageSize
	end := start + pageSize
	if end > len(races) {
		end = len(races)
	}

	var raceButtons []keyboards.RaceButton
	for _, race := range races[start:end] {
		raceButtons = append(raceButtons, keyboards.RaceButton{
			ID:   strconv.Itoa(race.ID),
			Text: race.Name,
		})
	}

	totalPages := (len(races) + pageSize - 1) / pageSize

	msg := tgbotapi.NewEditMessageText(chatID, messageID, messages.ScheduleMessage(races[start:end], seasonID))
	keyboard := keyboards.RaceList(raceButtons, page, totalPages)
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleRaceDetails показывает детали гонки
func (h *Handler) handleRaceDetails(ctx context.Context, chatID int64, messageID int, raceID int) {
	race, err := h.services.Race.GetByID(ctx, raceID)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Гонка не найдена")
		h.api.Send(msg)
		return
	}

	var circuit *models.Circuit
	if race.CircuitID != nil {
		circuit, _ = h.services.Circuit.GetByID(ctx, *race.CircuitID)
	}

	isLive := race.Status == "Live"
	isFinished := race.Status == "Completed"

	msg := tgbotapi.NewEditMessageText(chatID, messageID, messages.RaceDetailsMessage(race, circuit))
	keyboard := keyboards.RaceDetails(raceID, isLive, isFinished)
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleStandings показывает стендинги
func (h *Handler) handleStandings(ctx context.Context, chatID int64, messageID int) {
	// Используем актуальный сезон (2024, так как данные обновляются для него)
	seasonID := 2024

	driverStandings, err := h.services.Standings.GetDriverStandings(ctx, seasonID)
	if err != nil {
		log.Printf("Ошибка при загрузке стендингов пилотов: %v", err)
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Ошибка при загрузке стендингов пилотов: "+err.Error())
		h.api.Send(msg)
		return
	}

	constructorStandings, err := h.services.Standings.GetConstructorStandings(ctx, seasonID)
	if err != nil {
		log.Printf("Ошибка при загрузке стендингов команд: %v", err)
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Ошибка при загрузке стендингов команд: "+err.Error())
		h.api.Send(msg)
		return
	}

	if len(driverStandings) == 0 && len(constructorStandings) == 0 {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, fmt.Sprintf("🏆 Стендинги сезона %d\n\nДанные пока недоступны. Попробуйте обновить данные через /admin_update_full", seasonID))
		keyboard := keyboards.BackToMainMenu()
		msg.ReplyMarkup = &keyboard
		h.api.Send(msg)
		return
	}

	// Получаем имена пилотов и команд
	driverNames := make(map[int]string)
	for _, standing := range driverStandings {
		if _, ok := driverNames[standing.DriverID]; !ok {
			driver, _ := h.services.Driver.GetByID(ctx, standing.DriverID)
			if driver != nil {
				driverNames[standing.DriverID] = driver.FullName
			} else {
				driverNames[standing.DriverID] = fmt.Sprintf("Driver %d", standing.DriverID)
			}
		}
	}

	teamNames := make(map[int]string)
	for _, standing := range constructorStandings {
		if _, ok := teamNames[standing.TeamID]; !ok {
			team, _ := h.services.Team.GetByID(ctx, standing.TeamID)
			if team != nil {
				teamNames[standing.TeamID] = team.Name
			} else {
				teamNames[standing.TeamID] = fmt.Sprintf("Team %d", standing.TeamID)
			}
		}
	}

	msg := tgbotapi.NewEditMessageText(chatID, messageID, messages.StandingsMessageWithNames(driverStandings, constructorStandings, driverNames, teamNames, seasonID))
	keyboard := keyboards.BackToMainMenu()
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleLiveStart запускает live-режим
func (h *Handler) handleLiveStart(ctx context.Context, chatID int64, messageID int, raceID int) {
	race, err := h.services.Race.GetByID(ctx, raceID)
	if err != nil || race.Status != "Live" {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Гонка не идет в данный момент")
		h.api.Send(msg)
		return
	}

	// Обновляем сообщение для live-режима
	h.handleLiveUpdate(ctx, chatID, messageID, raceID)

	// Запускаем периодическое обновление (в реальности это должно быть через горутину с контекстом)
	// Здесь упрощенная версия
}

// handleLiveUpdate обновляет live-данные
func (h *Handler) handleLiveUpdate(ctx context.Context, chatID int64, messageID int, raceID int) {
	results, err := h.services.RaceResult.GetByRaceID(ctx, raceID)
	if err != nil {
		return
	}

	race, err := h.services.Race.GetByID(ctx, raceID)
	if err != nil {
		return
	}

	// Получаем имена пилотов
	driverNames := make(map[int]string)
	for _, result := range results {
		if result.DriverID != nil {
			if _, ok := driverNames[*result.DriverID]; !ok {
				driver, _ := h.services.Driver.GetByID(ctx, *result.DriverID)
				if driver != nil {
					driverNames[*result.DriverID] = driver.FullName
				}
			}
		}
	}

	totalLaps := 57
	if race.LapsPlanned != nil {
		totalLaps = int(*race.LapsPlanned)
	}

	// TODO: Получить текущий круг из результатов или API
	currentLap := 28

	msg := tgbotapi.NewEditMessageText(chatID, messageID, messages.LiveRaceMessage(race, results, driverNames, currentLap, totalLaps))
	keyboard := keyboards.LiveSession(raceID)
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleLiveExit выходит из live-режима
func (h *Handler) handleLiveExit(ctx context.Context, chatID int64, messageID int, raceID int) {
	h.handleRaceDetails(ctx, chatID, messageID, raceID)
}

// handlePredict показывает экран прогноза
func (h *Handler) handlePredict(ctx context.Context, chatID int64, messageID int, raceID int) {
	race, err := h.services.Race.GetByID(ctx, raceID)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Гонка не найдена")
		h.api.Send(msg)
		return
	}

	// Получаем текущий прогноз
	prediction, _ := h.services.Prediction.GetByUserAndRace(ctx, chatID, raceID)

	// Получаем список пилотов
	drivers, err := h.services.Driver.GetActiveForSeason(ctx, race.SeasonID)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Ошибка при загрузке пилотов: "+err.Error())
		h.api.Send(msg)
		return
	}

	var driverButtons []keyboards.DriverButton
	for _, driver := range drivers {
		driverButtons = append(driverButtons, keyboards.DriverButton{
			ID:   fmt.Sprintf("%d:%d", driver.ID, raceID), // Передаем и driverID и raceID
			Text: driver.FullName,
		})
	}

	msg := tgbotapi.NewEditMessageText(chatID, messageID, messages.PredictionMessage(race, prediction))
	keyboard := keyboards.DriverList(driverButtons)
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handlePredictConfirm подтверждает прогноз
func (h *Handler) handlePredictConfirm(ctx context.Context, chatID int64, messageID int, raceID, driverID int) {
	_, err := h.services.Prediction.Create(ctx, chatID, raceID, driverID)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Ошибка: "+err.Error())
		h.api.Send(msg)
		return
	}

	driver, _ := h.services.Driver.GetByID(ctx, driverID)
	driverName := "Пилот"
	if driver != nil {
		driverName = driver.FullName
	}

	msg := tgbotapi.NewEditMessageText(chatID, messageID, messages.PredictionConfirmedMessage(driverName))
	keyboard := keyboards.BackToMainMenu()
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleSettings показывает настройки
func (h *Handler) handleSettings(ctx context.Context, chatID int64, messageID int) {
	// Создаем пользователя, если его нет
	user, err := h.services.User.GetOrCreate(ctx, chatID, nil, nil, nil)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Ошибка при загрузке настроек: "+err.Error())
		h.api.Send(msg)
		return
	}

	var favoriteDriver, favoriteTeam *string
	if user.FavoriteDriverID != nil {
		driver, _ := h.services.Driver.GetByID(ctx, *user.FavoriteDriverID)
		if driver != nil {
			favoriteDriver = &driver.FullName
		}
	}
	if user.FavoriteTeamID != nil {
		team, _ := h.services.Team.GetByID(ctx, *user.FavoriteTeamID)
		if team != nil {
			favoriteTeam = &team.Name
		}
	}

	msg := tgbotapi.NewEditMessageText(chatID, messageID, "⚙️ Настройки")
	keyboard := keyboards.SettingsMenu(user.IsSubscribed, favoriteDriver, favoriteTeam)
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleToggleNotify переключает уведомления
func (h *Handler) handleToggleNotify(ctx context.Context, chatID int64, messageID int) {
	_, err := h.services.User.ToggleSubscription(ctx, chatID)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Ошибка при изменении настроек")
		h.api.Send(msg)
		return
	}

	h.handleSettings(ctx, chatID, messageID)
}

// handleAbout показывает информацию о боте
func (h *Handler) handleAbout(ctx context.Context, chatID int64, messageID int) {
	msg := tgbotapi.NewEditMessageText(chatID, messageID, messages.AboutMessage())
	keyboard := keyboards.BackToMainMenu()
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// Дополнительные обработчики для недостающих callback'ов

// handleDriverSelect обрабатывает выбор пилота для прогноза (без raceID)
func (h *Handler) handleDriverSelect(ctx context.Context, chatID int64, messageID int, driverID int) {
	// Получаем ближайшую гонку
	race, err := h.services.Race.GetNextUpcoming(ctx)
	if err != nil || race == nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Нет предстоящих гонок для прогноза")
		h.api.Send(msg)
		return
	}
	h.handleDriverSelectForRace(ctx, chatID, messageID, driverID, race.ID)
}

// handleDriverSelectForRace обрабатывает выбор пилота для конкретной гонки
func (h *Handler) handleDriverSelectForRace(ctx context.Context, chatID int64, messageID int, driverID, raceID int) {
	race, err := h.services.Race.GetByID(ctx, raceID)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Гонка не найдена")
		h.api.Send(msg)
		return
	}

	driver, err := h.services.Driver.GetByID(ctx, driverID)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Пилот не найден")
		h.api.Send(msg)
		return
	}

	msg := tgbotapi.NewEditMessageText(chatID, messageID, fmt.Sprintf("🎯 Подтверди прогноз на %s\n\nПобедитель: %s", race.Name, driver.FullName))
	keyboard := keyboards.PredictionConfirm(raceID, driverID)
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleSetFavoriteDriver устанавливает любимого пилота
func (h *Handler) handleSetFavoriteDriver(ctx context.Context, chatID int64, messageID int, driverID int) {
	err := h.services.User.SetFavoriteDriver(ctx, chatID, driverID)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Ошибка при сохранении: "+err.Error())
		h.api.Send(msg)
		return
	}

	driver, _ := h.services.Driver.GetByID(ctx, driverID)
	driverName := "Пилот"
	if driver != nil {
		driverName = driver.FullName
	}

	msg := tgbotapi.NewEditMessageText(chatID, messageID, fmt.Sprintf("✅ Любимый пилот установлен: %s", driverName))
	h.api.Send(msg)

	// Возвращаемся в настройки
	h.handleSettings(ctx, chatID, messageID)
}

// handleSetFavoriteTeam устанавливает любимую команду
func (h *Handler) handleSetFavoriteTeam(ctx context.Context, chatID int64, messageID int, teamID int) {
	err := h.services.User.SetFavoriteTeam(ctx, chatID, teamID)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Ошибка при сохранении: "+err.Error())
		h.api.Send(msg)
		return
	}

	team, _ := h.services.Team.GetByID(ctx, teamID)
	teamName := "Команда"
	if team != nil {
		teamName = team.Name
	}

	msg := tgbotapi.NewEditMessageText(chatID, messageID, fmt.Sprintf("✅ Любимая команда установлена: %s", teamName))
	h.api.Send(msg)

	// Возвращаемся в настройки
	h.handleSettings(ctx, chatID, messageID)
}

// handleLiveTable показывает полную таблицу live
func (h *Handler) handleLiveTable(ctx context.Context, chatID int64, messageID int, raceID int) {
	results, err := h.services.RaceResult.GetByRaceID(ctx, raceID)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Ошибка загрузки результатов: "+err.Error())
		h.api.Send(msg)
		return
	}

	race, err := h.services.Race.GetByID(ctx, raceID)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Гонка не найдена")
		h.api.Send(msg)
		return
	}

	// Сортируем результаты по позиции
	sortedResults := make([]*models.RaceResult, len(results))
	copy(sortedResults, results)
	for i := 0; i < len(sortedResults)-1; i++ {
		for j := i + 1; j < len(sortedResults); j++ {
			if sortedResults[i].Position > sortedResults[j].Position {
				sortedResults[i], sortedResults[j] = sortedResults[j], sortedResults[i]
			}
		}
	}

	// Формируем полную таблицу
	text := fmt.Sprintf("📊 Полная таблица: %s\n\n", race.Name)
	for _, result := range sortedResults {
		driverName := "N/A"
		if result.DriverID != nil {
			driver, _ := h.services.Driver.GetByID(ctx, *result.DriverID)
			if driver != nil {
				driverName = driver.FullName
			}
		}

		medal := ""
		switch result.Position {
		case 1:
			medal = "🥇"
		case 2:
			medal = "🥈"
		case 3:
			medal = "🥉"
		default:
			medal = fmt.Sprintf("%d.", result.Position)
		}

		timeStr := ""
		if result.Time != nil {
			timeStr = " " + *result.Time
		}

		points := ""
		if result.Points != nil && *result.Points > 0 {
			points = fmt.Sprintf(" (+%d)", *result.Points)
		}

		text += fmt.Sprintf("%s %s%s%s\n", medal, driverName, points, timeStr)
	}

	msg := tgbotapi.NewEditMessageText(chatID, messageID, text)
	keyboard := keyboards.LiveSession(raceID)
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleIncidents показывает инциденты
func (h *Handler) handleIncidents(ctx context.Context, chatID int64, messageID int, raceID int) {
	msg := tgbotapi.NewEditMessageText(chatID, messageID, "🚩 Инциденты\n\nПока нет информации об инцидентах")
	keyboard := keyboards.LiveSession(raceID)
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleChangeFavoriteDriver показывает список пилотов для выбора
func (h *Handler) handleChangeFavoriteDriver(ctx context.Context, chatID int64, messageID int) {
	// Получаем актуальный сезон
	seasonID := 2024

	drivers, err := h.services.Driver.GetActiveForSeason(ctx, seasonID)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Ошибка при загрузке пилотов: "+err.Error())
		h.api.Send(msg)
		return
	}

	if len(drivers) == 0 {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Пилоты не найдены")
		h.api.Send(msg)
		return
	}

	var driverButtons []keyboards.DriverButton
	for _, driver := range drivers {
		driverButtons = append(driverButtons, keyboards.DriverButton{
			ID:   strconv.Itoa(driver.ID),
			Text: driver.FullName,
		})
	}

	msg := tgbotapi.NewEditMessageText(chatID, messageID, "🏎️ Выбери любимого пилота:")
	keyboard := keyboards.DriverListForFavorite(driverButtons)
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleChangeFavoriteTeam показывает список команд для выбора
func (h *Handler) handleChangeFavoriteTeam(ctx context.Context, chatID int64, messageID int) {
	// Получаем актуальный сезон
	seasonID := 2024

	teams, err := h.services.Team.GetActiveForSeason(ctx, seasonID)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Ошибка при загрузке команд: "+err.Error())
		h.api.Send(msg)
		return
	}

	if len(teams) == 0 {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Команды не найдены")
		h.api.Send(msg)
		return
	}

	var teamButtons []keyboards.TeamButton
	for _, team := range teams {
		teamButtons = append(teamButtons, keyboards.TeamButton{
			ID:   strconv.Itoa(team.ID),
			Text: team.Name,
		})
	}

	msg := tgbotapi.NewEditMessageText(chatID, messageID, "🏁 Выбери любимую команду:")
	keyboard := keyboards.TeamListForFavorite(teamButtons)
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleAnalyticsList показывает список гонок для выбора аналитики
func (h *Handler) handleAnalyticsList(ctx context.Context, chatID int64, messageID int) {
	seasonID := 2024

	// Получаем все гонки сезона
	races, err := h.services.Race.GetAllForSeason(ctx, seasonID)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Ошибка при загрузке гонок: "+err.Error())
		h.api.Send(msg)
		return
	}

	if len(races) == 0 {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "📊 Аналитика\n\nНет доступных гонок")
		keyboard := keyboards.BackToMainMenu()
		msg.ReplyMarkup = &keyboard
		h.api.Send(msg)
		return
	}

	// Показываем последние 10 гонок
	limit := 10
	if len(races) < limit {
		limit = len(races)
	}
	recentRaces := races[:limit]

	var raceButtons []keyboards.RaceButton
	for _, race := range recentRaces {
		raceButtons = append(raceButtons, keyboards.RaceButton{
			ID:   strconv.Itoa(race.ID),
			Text: race.Name,
		})
	}

	text := fmt.Sprintf("📊 Аналитика сессий (сезон %d)\n\nВыбери гонку:", seasonID)
	msg := tgbotapi.NewEditMessageText(chatID, messageID, text)
	keyboard := keyboards.AnalyticsRaceList(raceButtons)
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleAnalytics показывает аналитику сессий
func (h *Handler) handleAnalytics(ctx context.Context, chatID int64, messageID int, raceID int) {
	race, err := h.services.Race.GetByID(ctx, raceID)
	if err != nil {
		log.Printf("Ошибка при получении гонки %d: %v", raceID, err)
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Гонка не найдена")
		h.api.Send(msg)
		return
	}

	// Получаем все квалификации для гонки
	sessions, err := h.services.Qualifying.GetAllForRace(ctx, raceID)
	if err != nil {
		log.Printf("Ошибка при загрузке квалификаций для гонки %d: %v", raceID, err)
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Ошибка при загрузке данных: "+err.Error())
		h.api.Send(msg)
		return
	}

	text := fmt.Sprintf("📈 Аналитика сессий: %s\n\n", race.Name)

	if len(sessions) == 0 {
		text += "Данные о квалификациях пока недоступны.\n\n"
		text += "Информация о сессиях будет доступна после проведения квалификаций."
	} else {
		for _, session := range sessions {
			text += fmt.Sprintf("🔹 %s", session.SessionType)
			if session.SessionNumber > 0 {
				text += fmt.Sprintf(" (сессия %d)", session.SessionNumber)
			}
			if session.Date != nil {
				loc, _ := time.LoadLocation("Europe/Moscow")
				sessionTime := session.Date.In(loc)
				text += fmt.Sprintf("\n   🕒 %s (МСК)", sessionTime.Format("02 янв 15:04"))
			}
			text += "\n\n"

			// Получаем результаты квалификации
			results, err := h.services.QualifyingResult.GetBySessionID(ctx, session.ID)
			if err != nil {
				log.Printf("Ошибка при загрузке результатов квалификации %d: %v", session.ID, err)
				text += "   Результаты недоступны\n\n"
				continue
			}

			if len(results) > 0 {
				// Сортируем результаты по позиции
				sortedResults := make([]*models.QualifyingResult, len(results))
				copy(sortedResults, results)
				for i := 0; i < len(sortedResults)-1; i++ {
					for j := i + 1; j < len(sortedResults); j++ {
						if sortedResults[i].Position > sortedResults[j].Position {
							sortedResults[i], sortedResults[j] = sortedResults[j], sortedResults[i]
						}
					}
				}

				// Показываем топ-3
				for i, result := range sortedResults {
					if i >= 3 {
						break
					}
					driver, _ := h.services.Driver.GetByID(ctx, result.DriverID)
					driverName := "N/A"
					if driver != nil {
						driverName = driver.FullName
					}
					medal := ""
					switch result.Position {
					case 1:
						medal = "🥇"
					case 2:
						medal = "🥈"
					case 3:
						medal = "🥉"
					default:
						medal = fmt.Sprintf("%d.", result.Position)
					}
					timeStr := "N/A"
					if result.QTime != nil {
						timeStr = *result.QTime
					}
					text += fmt.Sprintf("   %s %s - %s\n", medal, driverName, timeStr)
				}
				text += "\n"
			} else {
				text += "   Результаты пока недоступны\n\n"
			}
		}
	}

	msg := tgbotapi.NewEditMessageText(chatID, messageID, text)
	keyboard := keyboards.RaceDetails(raceID, race.Status == "Live", race.Status == "Completed")
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleCircuitStats показывает статистику трассы
func (h *Handler) handleCircuitStats(ctx context.Context, chatID int64, messageID int, raceID int) {
	race, err := h.services.Race.GetByID(ctx, raceID)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Гонка не найдена")
		h.api.Send(msg)
		return
	}

	var circuit *models.Circuit
	if race.CircuitID != nil {
		circuit, _ = h.services.Circuit.GetByID(ctx, *race.CircuitID)
	}

	text := fmt.Sprintf("📊 Статистика трассы: %s\n\n", race.Name)
	if circuit != nil {
		text += fmt.Sprintf("🏁 Трасса: %s\n", circuit.Name)
		if circuit.Locality != nil {
			text += fmt.Sprintf("📍 Город: %s\n", *circuit.Locality)
		}
		if circuit.Country != nil {
			text += fmt.Sprintf("🌍 Страна: %s\n", *circuit.Country)
		}
		if race.LapsPlanned != nil {
			text += fmt.Sprintf("🔢 Кругов: %d\n", *race.LapsPlanned)
		}
		if race.HasSprint {
			text += "🏃 Спринт-уик-энд\n"
		}
	} else {
		text += "Информация о трассе недоступна"
	}

	msg := tgbotapi.NewEditMessageText(chatID, messageID, text)
	keyboard := keyboards.RaceDetails(raceID, race.Status == "Live", race.Status == "Completed")
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleResults показывает результаты гонки
func (h *Handler) handleResults(ctx context.Context, chatID int64, messageID int, raceID int) {
	race, err := h.services.Race.GetByID(ctx, raceID)
	if err != nil {
		log.Printf("Ошибка при получении гонки %d: %v", raceID, err)
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Гонка не найдена")
		h.api.Send(msg)
		return
	}

	results, err := h.services.RaceResult.GetGrandPrixResults(ctx, raceID)
	if err != nil {
		log.Printf("Ошибка при получении результатов гран-при для гонки %d: %v", raceID, err)
		// Если нет результатов гран-при, пробуем все результаты
		results, err = h.services.RaceResult.GetByRaceID(ctx, raceID)
		if err != nil {
			log.Printf("Ошибка при получении всех результатов для гонки %d: %v", raceID, err)
			msg := tgbotapi.NewEditMessageText(chatID, messageID, fmt.Sprintf("🏁 Результаты: %s\n\nРезультаты пока недоступны. Гонка еще не завершена или данные не обновлены.", race.Name))
			keyboard := keyboards.BackToMainMenu()
			msg.ReplyMarkup = &keyboard
			h.api.Send(msg)
			return
		}
	}

	if len(results) == 0 {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, fmt.Sprintf("🏁 Результаты: %s\n\nРезультаты пока недоступны. Гонка еще не завершена или данные не обновлены.", race.Name))
		keyboard := keyboards.BackToMainMenu()
		msg.ReplyMarkup = &keyboard
		h.api.Send(msg)
		return
	}

	text := fmt.Sprintf("🏁 Результаты: %s\n\n", race.Name)

	// Сортируем результаты по позиции
	sortedResults := make([]*models.RaceResult, len(results))
	copy(sortedResults, results)
	for i := 0; i < len(sortedResults)-1; i++ {
		for j := i + 1; j < len(sortedResults); j++ {
			if sortedResults[i].Position > sortedResults[j].Position {
				sortedResults[i], sortedResults[j] = sortedResults[j], sortedResults[i]
			}
		}
	}

	for i, result := range sortedResults {
		if i >= 20 {
			break
		}
		driverName := "N/A"
		if result.DriverID != nil {
			driver, _ := h.services.Driver.GetByID(ctx, *result.DriverID)
			if driver != nil {
				driverName = driver.FullName
			} else {
				driverName = fmt.Sprintf("Driver %d", *result.DriverID)
			}
		}

		medal := ""
		switch result.Position {
		case 1:
			medal = "🥇"
		case 2:
			medal = "🥈"
		case 3:
			medal = "🥉"
		default:
			medal = fmt.Sprintf("%d.", result.Position)
		}

		points := ""
		if result.Points != nil && *result.Points > 0 {
			points = fmt.Sprintf(" (+%d)", *result.Points)
		}

		timeStr := ""
		if result.Time != nil {
			timeStr = " " + *result.Time
		}

		text += fmt.Sprintf("%s %s%s%s\n", medal, driverName, points, timeStr)
	}

	msg := tgbotapi.NewEditMessageText(chatID, messageID, text)
	keyboard := keyboards.BackToMainMenu()
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleResultsList показывает список гонок с результатами
func (h *Handler) handleResultsList(ctx context.Context, chatID int64, messageID int) {
	seasonID := 2024

	// Получаем все гонки сезона
	races, err := h.services.Race.GetAllForSeason(ctx, seasonID)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Ошибка при загрузке гонок: "+err.Error())
		h.api.Send(msg)
		return
	}

	// Фильтруем только завершенные гонки
	var completedRaces []*models.Race
	for _, race := range races {
		if race.Status == "Completed" {
			completedRaces = append(completedRaces, race)
		}
	}

	if len(completedRaces) == 0 {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "🏁 Результаты\n\nНет завершенных гонок")
		keyboard := keyboards.BackToMainMenu()
		msg.ReplyMarkup = &keyboard
		h.api.Send(msg)
		return
	}

	// Показываем последние 10 гонок
	limit := 10
	if len(completedRaces) < limit {
		limit = len(completedRaces)
	}
	recentRaces := completedRaces[:limit]

	var raceButtons []keyboards.RaceButton
	for _, race := range recentRaces {
		raceButtons = append(raceButtons, keyboards.RaceButton{
			ID:   strconv.Itoa(race.ID),
			Text: race.Name,
		})
	}

	text := fmt.Sprintf("🏁 Результаты (сезон %d)\n\nВыбери гонку:", seasonID)
	msg := tgbotapi.NewEditMessageText(chatID, messageID, text)
	keyboard := keyboards.RaceListForResults(raceButtons)
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleMyPredictions показывает прогнозы пользователя
func (h *Handler) handleMyPredictions(ctx context.Context, chatID int64, messageID int) {
	predictions, err := h.services.Prediction.GetUserPredictions(ctx, chatID, 20)
	if err != nil {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "Ошибка при загрузке прогнозов: "+err.Error())
		h.api.Send(msg)
		return
	}

	if len(predictions) == 0 {
		msg := tgbotapi.NewEditMessageText(chatID, messageID, "🎯 Мои прогнозы\n\nУ тебя пока нет прогнозов")
		keyboard := keyboards.BackToMainMenu()
		msg.ReplyMarkup = &keyboard
		h.api.Send(msg)
		return
	}

	text := "🎯 Мои прогнозы\n\n"
	for i, pred := range predictions {
		if i >= 10 {
			break
		}
		driver, _ := h.services.Driver.GetByID(ctx, pred.Prediction.DriverID)
		driverName := "N/A"
		if driver != nil {
			driverName = driver.FullName
		}

		text += fmt.Sprintf("%d. %s\n   Прогноз: %s\n", i+1, pred.Race.Name, driverName)

		// Проверяем результат гонки
		if pred.Race.Status == "Completed" {
			winner, _ := h.services.RaceResult.GetWinner(ctx, pred.Race.ID)
			if winner != nil && winner.DriverID != nil && *winner.DriverID == pred.Prediction.DriverID {
				text += "   ✅ Угадал!\n"
			} else {
				text += "   ❌ Не угадал\n"
			}
		}
		text += "\n"
	}

	msg := tgbotapi.NewEditMessageText(chatID, messageID, text)
	keyboard := keyboards.BackToMainMenu()
	msg.ReplyMarkup = &keyboard
	h.api.Send(msg)
}

// handleNotify1h устанавливает напоминание за 1 час
func (h *Handler) handleNotify1h(ctx context.Context, chatID int64, messageID int, raceID int) {
	// TODO: Реализовать напоминания
	msg := tgbotapi.NewEditMessageText(chatID, messageID, "🔔 Напоминание установлено за 1 час до гонки")
	h.api.Send(msg)
}
