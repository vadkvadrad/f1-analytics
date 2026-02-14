package messages

import (
	"fmt"
	"f1-analytics/internal/models"
	"time"
)

// WelcomeMessage создает приветственное сообщение
func WelcomeMessage() string {
	return `🏎️ F1 Analytics Bot 2026

Добро пожаловать! Следи за сезоном в реальном времени.

Что хочешь посмотреть?`
}

// ScheduleMessage создает сообщение со списком гонок
func ScheduleMessage(races []*models.Race, seasonID int) string {
	msg := fmt.Sprintf("📅 Ближайшие гонки (сезон %d)\n\n", seasonID)

	for i, race := range races {
		timeUntil := time.Until(race.Date)
		days := int(timeUntil.Hours() / 24)
		hours := int(timeUntil.Hours()) % 24

		msg += fmt.Sprintf("%d. %s", i+1, race.Name)
		if days > 0 {
			msg += fmt.Sprintf("    ⏳ через %d дней", days)
		} else if hours > 0 {
			msg += fmt.Sprintf("    ⏳ через %d часов", hours)
		}

		// Форматируем дату
		loc, _ := time.LoadLocation("Europe/Moscow")
		raceTime := race.Date.In(loc)
		msg += fmt.Sprintf("\n   🕒 %s (МСК)", raceTime.Format("02 янв 15:04"))

		// Ищем квалификацию
		if race.HasSprint && race.SprintDate != nil {
			qualTime := race.SprintDate.In(loc)
			msg += fmt.Sprintf("   Qualifying: %s", qualTime.Format("01 янв"))
		}

		msg += "\n\n"
	}

	msg += "Выбери гонку для деталей:"
	return msg
}

// RaceDetailsMessage создает сообщение с деталями гонки
func RaceDetailsMessage(race *models.Race, circuit *models.Circuit) string {
	loc, _ := time.LoadLocation("Europe/Moscow")
	raceTime := race.Date.In(loc)

	msg := fmt.Sprintf("🏎️ %s\n", race.Name)
	if circuit != nil {
		msg += fmt.Sprintf("📍 %s, %s\n", *circuit.Locality, *circuit.Country)
	}

	// Квалификация
	if race.HasSprint && race.SprintDate != nil {
		qualTime := race.SprintDate.In(loc)
		msg += fmt.Sprintf("🗓 %s – Qualifying\n", qualTime.Format("02 янв"))
	}

	msg += fmt.Sprintf("🗓 %s – Race %s МСК\n\n", raceTime.Format("02 янв"), raceTime.Format("15:04"))

	// Время до гонки
	timeUntil := time.Until(race.Date)
	if timeUntil > 0 {
		days := int(timeUntil.Hours() / 24)
		hours := int(timeUntil.Hours()) % 24
		minutes := int(timeUntil.Minutes()) % 60
		msg += fmt.Sprintf("⏳ До гонки: %d дней %d часов %d минут\n", days, hours, minutes)
	}

	msg += "\nЧто дальше?"
	return msg
}

// LiveRaceMessage создает сообщение для live-режима
func LiveRaceMessage(race *models.Race, results []*models.RaceResult, driverNames map[int]string, lap, totalLaps int) string {
	msg := fmt.Sprintf("⚡ Live: %s – Race\n\n", race.Name)

	// Топ-10 позиций
	for i, result := range results {
		if i >= 10 {
			break
		}

		medal := ""
		switch i {
		case 0:
			medal = "🥇"
		case 1:
			medal = "🥈"
		case 2:
			medal = "🥉"
		default:
			medal = fmt.Sprintf("%d.", i+1)
		}

		driverName := "N/A"
		if result.DriverID != nil {
			if name, ok := driverNames[*result.DriverID]; ok {
				driverName = name
			} else {
				driverName = fmt.Sprintf("Driver %d", *result.DriverID)
			}
		}

		gap := ""
		if result.Time != nil && i > 0 {
			gap = *result.Time
		} else if i == 0 {
			gap = "+0.0s"
		}

		msg += fmt.Sprintf("%s %s     %s\n", medal, driverName, gap)
	}

	msg += fmt.Sprintf("\nКруг %d/%d   |   Погода: сухо   |   Обновлено: %s",
		lap, totalLaps, time.Now().Format("15:04"))

	return msg
}

// StandingsMessage создает сообщение со стендингами
func StandingsMessage(driverStandings []*models.DriverStanding, constructorStandings []*models.ConstructorStanding, seasonID int) string {
	msg := fmt.Sprintf("🏆 Driver Standings %d\n\n", seasonID)

	for i, standing := range driverStandings {
		if i >= 20 {
			break
		}

		wins := ""
		if standing.Wins > 0 {
			for j := 0; j < int(standing.Wins) && j < 3; j++ {
				wins += "🏆"
			}
		}

		position := "N/A"
		if standing.Position != nil {
			position = fmt.Sprintf("%d", *standing.Position)
		}

		points := "0"
		if standing.Points != nil {
			points = fmt.Sprintf("%d", *standing.Points)
		}

		msg += fmt.Sprintf("%s. Driver %d      %s pts   %s\n",
			position, standing.DriverID, points, wins)
	}

	msg += "\nКонструкторы:\n"
	for i, standing := range constructorStandings {
		if i >= 10 {
			break
		}

		position := "N/A"
		if standing.Position != nil {
			position = fmt.Sprintf("%d", *standing.Position)
		}

		points := "0"
		if standing.Points != nil {
			points = fmt.Sprintf("%d", *standing.Points)
		}

		msg += fmt.Sprintf("%s. Team %d        %s pts\n",
			position, standing.TeamID, points)
	}

	return msg
}

// StandingsMessageWithNames создает сообщение со стендингами с именами пилотов и команд
func StandingsMessageWithNames(driverStandings []*models.DriverStanding, constructorStandings []*models.ConstructorStanding, driverNames map[int]string, teamNames map[int]string, seasonID int) string {
	msg := fmt.Sprintf("🏆 Стендинги сезона %d\n\n", seasonID)
	msg += "👤 Пилоты:\n\n"

	// Сортируем по позиции
	sortedDrivers := make([]*models.DriverStanding, len(driverStandings))
	copy(sortedDrivers, driverStandings)
	for i := 0; i < len(sortedDrivers)-1; i++ {
		for j := i + 1; j < len(sortedDrivers); j++ {
			posI := 999
			posJ := 999
			if sortedDrivers[i].Position != nil {
				posI = int(*sortedDrivers[i].Position)
			}
			if sortedDrivers[j].Position != nil {
				posJ = int(*sortedDrivers[j].Position)
			}
			if posI > posJ {
				sortedDrivers[i], sortedDrivers[j] = sortedDrivers[j], sortedDrivers[i]
			}
		}
	}

	for i, standing := range sortedDrivers {
		if i >= 20 {
			break
		}

		if standing.Position == nil {
			continue
		}

		wins := ""
		if standing.Wins > 0 {
			wins = fmt.Sprintf(" (%d побед)", standing.Wins)
		}

		points := "0"
		if standing.Points != nil {
			points = fmt.Sprintf("%d", *standing.Points)
		}

		driverName := driverNames[standing.DriverID]
		if driverName == "" {
			driverName = fmt.Sprintf("Driver %d", standing.DriverID)
		}

		medal := ""
		switch *standing.Position {
		case 1:
			medal = "🥇"
		case 2:
			medal = "🥈"
		case 3:
			medal = "🥉"
		default:
			medal = fmt.Sprintf("%d.", *standing.Position)
		}

		msg += fmt.Sprintf("%s %s\n   %s pts%s\n\n", medal, driverName, points, wins)
	}

	msg += "\n🏁 Команды:\n\n"

	// Сортируем команды по позиции
	sortedTeams := make([]*models.ConstructorStanding, len(constructorStandings))
	copy(sortedTeams, constructorStandings)
	for i := 0; i < len(sortedTeams)-1; i++ {
		for j := i + 1; j < len(sortedTeams); j++ {
			posI := 999
			posJ := 999
			if sortedTeams[i].Position != nil {
				posI = int(*sortedTeams[i].Position)
			}
			if sortedTeams[j].Position != nil {
				posJ = int(*sortedTeams[j].Position)
			}
			if posI > posJ {
				sortedTeams[i], sortedTeams[j] = sortedTeams[j], sortedTeams[i]
			}
		}
	}

	for i, standing := range sortedTeams {
		if i >= 10 {
			break
		}

		if standing.Position == nil {
			continue
		}

		points := "0"
		if standing.Points != nil {
			points = fmt.Sprintf("%d", *standing.Points)
		}

		teamName := teamNames[standing.TeamID]
		if teamName == "" {
			teamName = fmt.Sprintf("Team %d", standing.TeamID)
		}

		medal := ""
		switch *standing.Position {
		case 1:
			medal = "🥇"
		case 2:
			medal = "🥈"
		case 3:
			medal = "🥉"
		default:
			medal = fmt.Sprintf("%d.", *standing.Position)
		}

		msg += fmt.Sprintf("%s %s\n   %s pts\n\n", medal, teamName, points)
	}

	return msg
}

// PredictionMessage создает сообщение для прогноза
func PredictionMessage(race *models.Race, currentPrediction *models.Prediction) string {
	msg := fmt.Sprintf("🎯 Твой прогноз на %s\n\n", race.Name)

	if currentPrediction == nil {
		msg += "Текущий выбор: никто не выбран\n\n"
	} else {
		msg += fmt.Sprintf("Текущий выбор: Driver %d\n\n", currentPrediction.DriverID)
	}

	msg += "Выбери фаворита:"
	return msg
}

// PredictionConfirmedMessage создает сообщение о подтверждении прогноза
func PredictionConfirmedMessage(driverName string) string {
	return fmt.Sprintf("✅ Твой прогноз принят! %s ×2.0", driverName)
}

// AboutMessage создает сообщение "О боте"
func AboutMessage() string {
	return `ℹ️ F1 Analytics Bot 2026

Бот для отслеживания Формулы-1 в реальном времени.

Возможности:
• 📅 Расписание гонок
• ⚡ Live-обновления во время сессий
• 🏆 Текущие стендинги
• 🎯 Прогнозы на гонки
• 🔔 Уведомления о предстоящих событиях
• 📊 Детальная аналитика

Версия: 1.0.0`
}

