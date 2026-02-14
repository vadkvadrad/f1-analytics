package keyboards

import (
	"strconv"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// MainMenu создает главное меню
func MainMenu() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("📅 Расписание", "schedule"),
			tgbotapi.NewInlineKeyboardButtonData("🏆 Стендинги", "standings"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("⚡ Live сессия", "live"),
			tgbotapi.NewInlineKeyboardButtonData("📊 Аналитика", "analytics"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🏁 Результаты", "results"),
			tgbotapi.NewInlineKeyboardButtonData("🎯 Мои прогнозы", "predictions"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("⚙️ Настройки", "settings"),
			tgbotapi.NewInlineKeyboardButtonData("ℹ️ О боте", "about"),
		),
	)
}

// BackToMainMenu создает кнопку "Назад"
func BackToMainMenu() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("← Назад", "main_menu"),
		),
	)
}

// RaceList создает клавиатуру со списком гонок
func RaceList(races []RaceButton, page, totalPages int) tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton

	// Кнопки гонок (по 1 в ряд)
	for _, race := range races {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(race.Text, "race:"+race.ID),
		))
	}

	// Навигация по страницам
	if totalPages > 1 {
		var navRow []tgbotapi.InlineKeyboardButton
		if page > 1 {
			navRow = append(navRow, tgbotapi.NewInlineKeyboardButtonData("←", "schedule:page:"+strconv.Itoa(page-1)))
		}
		navRow = append(navRow, tgbotapi.NewInlineKeyboardButtonData(
			"Страница "+strconv.Itoa(page)+"/"+strconv.Itoa(totalPages),
			"noop",
		))
		if page < totalPages {
			navRow = append(navRow, tgbotapi.NewInlineKeyboardButtonData("→", "schedule:page:"+strconv.Itoa(page+1)))
		}
		rows = append(rows, navRow)
	}

	// Кнопки управления
	rows = append(rows, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("🔄 Обновить", "schedule_refresh"),
		tgbotapi.NewInlineKeyboardButtonData("← Назад", "main_menu"),
	))

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

// RaceDetails создает клавиатуру для деталей гонки
func RaceDetails(raceID int, isLive, isFinished bool) tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton
	raceIDStr := strconv.Itoa(raceID)

	rows = append(rows, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("📊 Статистика трассы", "circuit:"+raceIDStr),
		tgbotapi.NewInlineKeyboardButtonData("📈 Аналитика сессий", "analytics:"+raceIDStr),
	))

	if !isFinished {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🎯 Сделать прогноз", "predict:"+raceIDStr),
		))
	}

	if isLive {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("⚡ Смотреть Live", "live:"+raceIDStr),
		))
	} else if !isFinished {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🔔 Напомнить за 1 час", "notify_1h:"+raceIDStr),
		))
	}

	if isFinished {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🏁 Результаты", "results:"+raceIDStr),
		))
	}

	rows = append(rows, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("← Назад к списку", "schedule"),
	))

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

// LiveSession создает клавиатуру для live-сессии
func LiveSession(raceID int) tgbotapi.InlineKeyboardMarkup {
	raceIDStr := strconv.Itoa(raceID)
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🔄 Обновить сейчас", "live_refresh:"+raceIDStr),
			tgbotapi.NewInlineKeyboardButtonData("📊 Полная таблица", "live_table:"+raceIDStr),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🚩 Инциденты", "incidents:"+raceIDStr),
			tgbotapi.NewInlineKeyboardButtonData("← Выйти из Live", "live_exit:"+raceIDStr),
		),
	)
}

// DriverList создает клавиатуру со списком пилотов для прогноза
func DriverList(drivers []DriverButton) tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton

	// Группируем по 3 пилота в ряд
	for i := 0; i < len(drivers); i += 3 {
		var row []tgbotapi.InlineKeyboardButton
		for j := i; j < i+3 && j < len(drivers); j++ {
			// ID может быть в формате "driverID:raceID" или просто "driverID"
			row = append(row, tgbotapi.NewInlineKeyboardButtonData(
				drivers[j].Text,
				"driver:"+drivers[j].ID,
			))
		}
		rows = append(rows, row)
	}

	rows = append(rows, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("❌ Отмена", "predict_cancel"),
	))

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

// PredictionConfirm создает клавиатуру для подтверждения прогноза
func PredictionConfirm(raceID, driverID int) tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("✅ Подтвердить", "predict_confirm:"+strconv.Itoa(raceID)+":"+strconv.Itoa(driverID)),
			tgbotapi.NewInlineKeyboardButtonData("❌ Отмена", "predict_cancel"),
		),
	)
}

// SettingsMenu создает меню настроек
func SettingsMenu(userSubscribed bool, favoriteDriver, favoriteTeam *string) tgbotapi.InlineKeyboardMarkup {
	notifyStatus := "Выкл"
	if userSubscribed {
		notifyStatus = "Вкл"
	}

	var rows [][]tgbotapi.InlineKeyboardButton

	rows = append(rows, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("🔔 Уведомления 24ч: "+notifyStatus, "toggle_notify_24h"),
	))

	if favoriteDriver != nil {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🏎️ Любимый пилот: "+*favoriteDriver, "change_favorite_driver"),
		))
	} else {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🏎️ Выбрать пилота", "change_favorite_driver"),
		))
	}

	if favoriteTeam != nil {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🏁 Любимая команда: "+*favoriteTeam, "change_favorite_team"),
		))
	} else {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🏁 Выбрать команду", "change_favorite_team"),
		))
	}

	rows = append(rows, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("← Назад", "main_menu"),
	))

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

type RaceButton struct {
	ID   string
	Text string
}

type DriverButton struct {
	ID   string
	Text string
}

type TeamButton struct {
	ID   string
	Text string
}

// DriverListForFavorite создает клавиатуру со списком пилотов для выбора любимого
func DriverListForFavorite(drivers []DriverButton) tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton

	// Группируем по 2 пилота в ряд для удобства
	for i := 0; i < len(drivers); i += 2 {
		var row []tgbotapi.InlineKeyboardButton
		for j := i; j < i+2 && j < len(drivers); j++ {
			row = append(row, tgbotapi.NewInlineKeyboardButtonData(
				drivers[j].Text,
				"favorite_driver:"+drivers[j].ID,
			))
		}
		rows = append(rows, row)
	}

	rows = append(rows, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("← Назад", "settings"),
	))

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

// TeamListForFavorite создает клавиатуру со списком команд для выбора любимой
func TeamListForFavorite(teams []TeamButton) tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton

	// Группируем по 2 команды в ряд
	for i := 0; i < len(teams); i += 2 {
		var row []tgbotapi.InlineKeyboardButton
		for j := i; j < i+2 && j < len(teams); j++ {
			row = append(row, tgbotapi.NewInlineKeyboardButtonData(
				teams[j].Text,
				"favorite_team:"+teams[j].ID,
			))
		}
		rows = append(rows, row)
	}

	rows = append(rows, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("← Назад", "settings"),
	))

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

// RaceListForResults создает клавиатуру со списком гонок для просмотра результатов
func RaceListForResults(races []RaceButton) tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton

	// Кнопки гонок (по 1 в ряд)
	for _, race := range races {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(race.Text, "results:"+race.ID),
		))
	}

	rows = append(rows, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("← Назад", "main_menu"),
	))

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

// AnalyticsRaceList создает клавиатуру со списком гонок для аналитики
func AnalyticsRaceList(races []RaceButton) tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton

	// Кнопки гонок (по 1 в ряд)
	for _, race := range races {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(race.Text, "analytics:"+race.ID),
		))
	}

	rows = append(rows, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("← Назад", "main_menu"),
	))

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}
