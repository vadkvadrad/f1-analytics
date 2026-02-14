package updater

import (
	"context"
	"f1-analytics/internal/api/apisports"
	"f1-analytics/internal/api/openf1"
	"f1-analytics/internal/models"
	"f1-analytics/internal/services"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
)

// adjustDateForSeason корректирует дату для нового сезона (сдвигает на год)
func adjustDateForSeason(date time.Time, oldSeason, newSeason int) time.Time {
	yearDiff := newSeason - oldSeason
	return date.AddDate(yearDiff, 0, 0)
}

// adjustDateForSeasonPtr корректирует дату для нового сезона (для указателей)
func adjustDateForSeasonPtr(date *time.Time, oldSeason, newSeason int) *time.Time {
	if date == nil {
		return nil
	}
	adjusted := adjustDateForSeason(*date, oldSeason, newSeason)
	return &adjusted
}

type Updater struct {
	apiSportsClient *apisports.Client
	openF1Client    *openf1.Client
	services        *services.Services
	db              *gorm.DB
}

// GetServices возвращает сервисы (для доступа из HTTP handlers)
func (u *Updater) GetServices() *services.Services {
	return u.services
}

// GetDB возвращает подключение к БД (для доступа из HTTP handlers)
func (u *Updater) GetDB() *gorm.DB {
	return u.db
}

// NewUpdater создает новый экземпляр Updater
func NewUpdater(apiSportsKey string, svc *services.Services, db *gorm.DB) *Updater {
	return &Updater{
		apiSportsClient: apisports.NewClient(apiSportsKey),
		openF1Client:    openf1.NewClient(),
		services:        svc,
		db:              db,
	}
}

// UpdateSeasons обновляет список сезонов
func (u *Updater) UpdateSeasons(ctx context.Context) error {
	log.Println("Обновление сезонов...")

	response, err := u.apiSportsClient.GetSeasons()
	if err != nil {
		return fmt.Errorf("ошибка получения сезонов: %w", err)
	}

	// Если API не вернул сезонов, просто возвращаемся - ничего не делаем
	if len(response.Response) == 0 {
		log.Println("API не вернул сезонов, пропускаем обновление")
		return nil
	}

	// Получаем доступ к БД через репозиторий (используем RaceRepository, так как он имеет доступ к БД)
	// В будущем можно создать SeasonRepository, но пока используем прямой доступ через GORM
	// Для этого нужно добавить db в Updater или использовать существующий репозиторий

	// Используем RaceService для получения доступа к БД через репозиторий
	// Но лучше создать метод в RaceRepository для сохранения сезонов или использовать прямой доступ

	// Временно используем прямой доступ через GORM (нужно добавить db в Updater)
	// Или создаем SeasonRepository

	// Пока сохраняем через RaceRepository, используя его доступ к БД
	// Но лучше создать отдельный метод или использовать существующий репозиторий

	// Используем обходной путь: сохраняем через создание временной гонки или используем прямой доступ
	// Для простоты, создадим SeasonRepository или добавим db в Updater

	// Пока используем прямой доступ через services (если есть доступ к БД)
	// Или создаем SeasonRepository

	// ВРЕМЕННОЕ РЕШЕНИЕ: используем прямой доступ через GORM
	// Нужно добавить db *gorm.DB в Updater или создать SeasonRepository

	// Для начала, просто логируем, что сезоны нужно сохранить
	// Позже добавим SeasonRepository

	// ВРЕМЕННО: сохраняем через создание временной записи в БД
	// Используем RaceRepository для получения доступа к БД
	// Но это не идеально, лучше создать SeasonRepository

	for _, seasonID := range response.Response {
		season := &models.Season{
			ID:        seasonID,
			Name:      fmt.Sprintf("%d FIA Formula One World Championship", seasonID),
			IsCurrent: seasonID == time.Now().Year(),
			CreatedAt: time.Now(),
		}

		// Сохраняем сезон через GORM напрямую
		var existing models.Season
		err := u.db.WithContext(ctx).Where("id = ?", seasonID).First(&existing).Error
		if err != nil {
			// Сезон не найден, создаем новый
			err = u.db.WithContext(ctx).Create(season).Error
			if err != nil {
				log.Printf("Ошибка создания сезона %d: %v", seasonID, err)
			} else {
				log.Printf("✅ Создан сезон: %d", seasonID)
			}
		} else {
			// Сезон найден, обновляем
			season.CreatedAt = existing.CreatedAt // Сохраняем оригинальную дату создания
			err = u.db.WithContext(ctx).Model(&existing).Select("*").Updates(season).Error
			if err != nil {
				log.Printf("Ошибка обновления сезона %d: %v", seasonID, err)
			} else {
				log.Printf("✅ Обновлен сезон: %d", seasonID)
			}
		}
	}

	return nil
}

// UpdateRacesAndCircuits обновляет гонки и трассы
func (u *Updater) UpdateRacesAndCircuits(ctx context.Context, seasonID int) error {
	log.Printf("Обновление гонок и трасс для сезона %d...", seasonID)

	// Пытаемся получить данные для запрошенного сезона напрямую
	// Если не получится, используем fallback на доступные сезоны, но сохраняем оригинальный seasonID
	actualSeasonID := seasonID
	log.Printf("Попытка получить данные для сезона %d", seasonID)

	// Получаем трассы
	circuitsResp, err := u.apiSportsClient.GetCircuits()
	if err != nil {
		return fmt.Errorf("ошибка получения трасс: %w", err)
	}

	// Сохраняем трассы
	circuitMap := make(map[int]*models.Circuit)
	for _, apiCircuit := range circuitsResp.Response {
		// Извлекаем данные из правильных полей API
		locality := apiCircuit.Competition.Location.City
		if locality == "" {
			locality = apiCircuit.City
		}
		country := apiCircuit.Competition.Location.Country
		if country == "" {
			country = apiCircuit.Country
		}

		var localityPtr *string
		if locality != "" {
			localityPtr = &locality
		}
		var countryPtr *string
		if country != "" {
			countryPtr = &country
		}
		var imageURLPtr *string
		if apiCircuit.Image != "" {
			imageURLPtr = &apiCircuit.Image
		}

		circuit := &models.Circuit{
			APIExternalID: &apiCircuit.ID,
			Name:          apiCircuit.Name,
			Locality:      localityPtr,
			Country:       countryPtr,
			ImageURL:      imageURLPtr,
			CreatedAt:     time.Now(),
		}

		savedCircuit, err := u.services.Circuit.GetOrCreate(ctx, circuit)
		if err != nil {
			log.Printf("Ошибка сохранения трассы %s: %v", circuit.Name, err)
			continue
		}
		circuitMap[apiCircuit.ID] = savedCircuit
		log.Printf("Сохранена трасса: %s (ID: %d, API ID: %d)", savedCircuit.Name, savedCircuit.ID, apiCircuit.ID)
	}

	// Получаем гонки - пробуем получить последние доступные данные из API
	racesResp, err := u.apiSportsClient.GetRaces(actualSeasonID)
	if err != nil {
		log.Printf("Ошибка получения гонок для сезона %d: %v", actualSeasonID, err)
		// Пробуем получить данные для последних доступных сезонов (2024, 2023, 2022)
		for fallbackSeason := 2024; fallbackSeason >= 2022; fallbackSeason-- {
			if fallbackSeason == actualSeasonID {
				continue
			}
			log.Printf("Пробуем получить гонки для сезона %d...", fallbackSeason)
			racesResp, err = u.apiSportsClient.GetRaces(fallbackSeason)
			if err == nil && len(racesResp.Response) > 0 {
				log.Printf("Найдены гонки для сезона %d: %d (используем для сезона %d)", fallbackSeason, len(racesResp.Response), seasonID)
				actualSeasonID = fallbackSeason
				break
			}
		}
		if err != nil || len(racesResp.Response) == 0 {
			log.Printf("Не удалось получить гонки из API для сезонов 2022-2024")
			return fmt.Errorf("API недоступен для получения гонок: %w", err)
		}
	}

	log.Printf("Получено гонок от API для сезона %d: %d", actualSeasonID, len(racesResp.Response))
	if len(racesResp.Response) == 0 {
		// Пробуем получить данные для последних доступных сезонов
		for fallbackSeason := 2024; fallbackSeason >= 2022; fallbackSeason-- {
			if fallbackSeason == actualSeasonID {
				continue
			}
			log.Printf("Пробуем получить гонки для сезона %d...", fallbackSeason)
			racesResp, err = u.apiSportsClient.GetRaces(fallbackSeason)
			if err == nil && len(racesResp.Response) > 0 {
				log.Printf("Найдены гонки для сезона %d: %d (используем для сезона %d)", fallbackSeason, len(racesResp.Response), seasonID)
				actualSeasonID = fallbackSeason
				break
			}
		}
		if len(racesResp.Response) == 0 {
			log.Printf("Не удалось получить гонки из API для сезонов 2022-2024")
			return fmt.Errorf("API не вернул данных для гонок")
		}
	}

	// Группируем гонки по уик-эндам
	raceWeekends := make(map[string][]apisports.Race)
	for _, race := range racesResp.Response {
		// Используем circuit_id + дату как ключ уик-энда
		if len(race.Date) < 10 {
			log.Printf("Пропущена гонка с некорректной датой: %s", race.Date)
			continue
		}
		key := fmt.Sprintf("%d_%s", race.Circuit.ID, race.Date[:10])
		raceWeekends[key] = append(raceWeekends[key], race)
	}

	log.Printf("Найдено уик-эндов: %d", len(raceWeekends))

	// Сортируем уик-энды по дате для правильного определения раунда
	type weekendInfo struct {
		key   string
		races []apisports.Race
		date  time.Time
	}
	weekends := make([]weekendInfo, 0, len(raceWeekends))
	for key, races := range raceWeekends {
		var firstDate time.Time
		if len(races) > 0 && races[0].Date != "" {
			if d, err := time.Parse(time.RFC3339, races[0].Date); err == nil {
				firstDate = d
			}
		}
		weekends = append(weekends, weekendInfo{key: key, races: races, date: firstDate})
	}

	// Сортируем по дате первой гонки уик-энда
	sort.Slice(weekends, func(i, j int) bool {
		if weekends[i].date.IsZero() {
			return false
		}
		if weekends[j].date.IsZero() {
			return true
		}
		return weekends[i].date.Before(weekends[j].date)
	})

	// Фильтруем уик-энды, оставляя только те, у которых есть основная гонка
	validWeekends := make([]weekendInfo, 0, len(weekends))
	for _, weekendInfo := range weekends {
		hasMainRace := false
		for _, race := range weekendInfo.races {
			if race.Type == "Race" {
				hasMainRace = true
				break
			}
		}
		if hasMainRace {
			validWeekends = append(validWeekends, weekendInfo)
		}
	}

	log.Printf("Уик-эндов с основной гонкой: %d из %d", len(validWeekends), len(weekends))

	// Обрабатываем каждый уик-энд
	weekendIndex := 0
	for _, weekendInfo := range validWeekends {
		weekendIndex++
		weekendRaces := weekendInfo.races
		var mainRace *apisports.Race
		var sprintRace *apisports.Race
		var qualifyingRaces []apisports.Race
		var sprintQualifyingRaces []apisports.Race

		// Разделяем по типам
		for i := range weekendRaces {
			race := weekendRaces[i]
			switch race.Type {
			case "Race":
				mainRace = &race
			case "Sprint":
				sprintRace = &race
			case "1st Qualifying", "2nd Qualifying", "3rd Qualifying", "Qualifying":
				qualifyingRaces = append(qualifyingRaces, race)
			case "Sprint Shootout":
				sprintQualifyingRaces = append(sprintQualifyingRaces, race)
			}
		}

		if mainRace == nil {
			continue
		}

		// Создаем основную гонку
		circuit := circuitMap[mainRace.Circuit.ID]
		if circuit == nil {
			log.Printf("Трасса не найдена для гонки %d", mainRace.ID)
			continue
		}

		raceDate, err := time.Parse(time.RFC3339, mainRace.Date)
		if err != nil {
			log.Printf("Ошибка парсинга даты %s: %v", mainRace.Date, err)
			continue
		}

		hasSprint := sprintRace != nil
		var sprintDate *time.Time
		var sprintLaps *int16
		if sprintRace != nil {
			sd, err := time.Parse(time.RFC3339, sprintRace.Date)
			if err == nil {
				sprintDate = &sd
			}
			if sprintRace.Laps.Total != nil {
				sl := int16(*sprintRace.Laps.Total)
				sprintLaps = &sl
			}
		}

		eventType := "grand_prix"
		if hasSprint {
			eventType = "sprint_weekend"
		}

		circuitID := circuit.ID

		// Извлекаем раунд из названия или используем порядковый номер
		round := int16(weekendIndex) // Раунд = порядковый номер валидного уик-энда с основной гонкой

		raceModel := &models.Race{
			SeasonID:           seasonID,
			Round:              round,
			Name:               mainRace.Competition.Name,
			CircuitID:          &circuitID,
			Country:            &mainRace.Competition.Location.Country,
			Locality:           &mainRace.Competition.Location.City,
			Date:               raceDate,
			Timezone:           mainRace.Timezone,
			Status:             extractStatus(mainRace.Status),
			EventType:          eventType,
			HasSprint:          hasSprint,
			SprintDate:         sprintDate,
			SprintLaps:         sprintLaps,
			SprintPointsSystem: "standard",
			LapsPlanned:        convertLaps(mainRace.Laps.Total),
			APIExternalID:      &mainRace.ID,
			UpdatedAt:          time.Now(),
		}

		savedRace, err := u.services.Race.GetOrCreate(ctx, raceModel)
		if err != nil {
			log.Printf("Ошибка сохранения гонки %s: %v", raceModel.Name, err)
			continue
		}
		log.Printf("Сохранена гонка: %s (ID: %d, API ID: %d, Round: %d)", savedRace.Name, savedRace.ID, *raceModel.APIExternalID, savedRace.Round)

		// Сохраняем квалификации
		for _, qualRace := range qualifyingRaces {
			qualDate, err := time.Parse(time.RFC3339, qualRace.Date)
			if err != nil {
				continue
			}

			sessionType := "qualifying"
			sessionNumber := extractQualifyingNumber(qualRace.Type)

			qualSession := &models.QualifyingSession{
				RaceID:        savedRace.ID,
				SessionType:   sessionType,
				SessionNumber: sessionNumber,
				Date:          &qualDate,
				CreatedAt:     time.Now(),
			}

			_, err = u.services.Qualifying.CreateSession(ctx, qualSession)
			if err != nil {
				log.Printf("Ошибка сохранения квалификации: %v", err)
			}
		}

		// Сохраняем спринт-квалификации
		for _, sqRace := range sprintQualifyingRaces {
			sqDate, err := time.Parse(time.RFC3339, sqRace.Date)
			if err != nil {
				continue
			}

			qualSession := &models.QualifyingSession{
				RaceID:        savedRace.ID,
				SessionType:   "sprint_qualifying",
				SessionNumber: 1,
				Date:          &sqDate,
				CreatedAt:     time.Now(),
			}

			_, err = u.services.Qualifying.CreateSession(ctx, qualSession)
			if err != nil {
				log.Printf("Ошибка сохранения спринт-квалификации: %v", err)
			}
		}
	}

	log.Printf("Обновлено гонок: %d", len(racesResp.Response))
	return nil
}

// UpdateDriversAndTeams обновляет пилотов и команды
func (u *Updater) UpdateDriversAndTeams(ctx context.Context, seasonID int) error {
	log.Printf("Обновление пилотов и команд для сезона %d...", seasonID)

	// API-Sports Free plan имеет доступ только к сезонам 2022-2024
	actualSeasonID := seasonID
	currentYear := time.Now().Year()

	if seasonID < 2022 {
		actualSeasonID = 2022
		log.Printf("Сезон %d недоступен, используем сезон %d", seasonID, actualSeasonID)
	} else if seasonID > 2024 {
		actualSeasonID = 2024
		log.Printf("Сезон %d недоступен (Free plan ограничен 2022-2024), используем сезон %d", seasonID, actualSeasonID)
	} else if seasonID > currentYear {
		actualSeasonID = 2024
		log.Printf("Сезон %d еще не начался, используем сезон %d", seasonID, actualSeasonID)
	}

	// Получаем команды напрямую из API
	teamsResp, err := u.apiSportsClient.GetTeams(seasonID)
	if err != nil {
		log.Printf("Ошибка получения команд для сезона %d: %v", seasonID, err)
		return fmt.Errorf("ошибка получения команд: %w", err)
	}

	log.Printf("Получено команд от API для сезона %d: %d", seasonID, len(teamsResp.Response))
	if len(teamsResp.Response) == 0 {
		log.Printf("API не вернул команд для сезона %d", seasonID)
		return nil
	}

	teamMap := make(map[int]*models.Team)
	for _, apiTeam := range teamsResp.Response {
		team := &models.Team{
			APIExternalID: &apiTeam.ID,
			Name:          apiTeam.Name,
			Nationality:   &apiTeam.Country.Name,
			Base:          &apiTeam.Base,
			ImageURL:      &apiTeam.Logo,
			CreatedAt:     time.Now(),
		}

		savedTeam, err := u.services.Team.GetOrCreate(ctx, team)
		if err != nil {
			log.Printf("Ошибка сохранения команды %s: %v", team.Name, err)
			continue
		}
		teamMap[apiTeam.ID] = savedTeam
		log.Printf("Сохранена команда: %s (ID: %d, API ID: %d)", savedTeam.Name, savedTeam.ID, apiTeam.ID)
	}

	// Получаем пилотов напрямую из API
	driversResp, err := u.apiSportsClient.GetDrivers(seasonID)
	if err != nil {
		log.Printf("Ошибка получения пилотов для сезона %d: %v", seasonID, err)
		// Пробуем извлечь из стендингов
		log.Printf("Пробуем извлечь пилотов из стендингов...")
		standingsResp, err := u.apiSportsClient.GetDriverStandings(seasonID)
		if err == nil && len(standingsResp.Response) > 0 {
			// Извлекаем пилотов из стендингов (код ниже обработает это)
			driversResp = &apisports.DriversResponse{Response: []apisports.Driver{}}
		} else {
			return fmt.Errorf("ошибка получения пилотов: %w", err)
		}
	}

	log.Printf("Получено пилотов от API: %d", len(driversResp.Response))

	// Если API не вернул пилотов, извлекаем их из стендингов
	if len(driversResp.Response) == 0 {
		log.Printf("API не вернул пилотов напрямую, извлекаем из стендингов...")
		standingsResp, err := u.apiSportsClient.GetDriverStandings(actualSeasonID)
		if err == nil && len(standingsResp.Response) > 0 {
			// Создаем уникальный набор пилотов из стендингов
			driverMap := make(map[int]bool)
			for _, standing := range standingsResp.Response {
				if !driverMap[standing.Driver.ID] {
					driverMap[standing.Driver.ID] = true
					// Создаем временный объект пилота из данных стендинга
					nameParts := strings.Fields(standing.Driver.Name)
					firstName := nameParts[0]
					lastName := strings.Join(nameParts[1:], " ")

					// В стендингах нет поля Image для Driver, оставляем NULL
					var imageURL *string

					driver := &models.Driver{
						APIExternalID: &standing.Driver.ID,
						FirstName:     firstName,
						LastName:      lastName,
						FullName:      standing.Driver.Name,
						ImageURL:      imageURL,
						CreatedAt:     time.Now(),
					}

					// При сохранении обновляем существующего пилота, если он есть
					savedDriver, err := u.services.Driver.GetOrCreate(ctx, driver)
					if err != nil {
						log.Printf("Ошибка сохранения пилота из стендингов %s: %v", driver.FullName, err)
					} else {
						// Пытаемся обновить пилота полными данными, если они доступны
						// Для этого нужно попробовать получить данные из API
						log.Printf("Сохранен пилот из стендингов: %s (ID: %d, API ID: %d)", savedDriver.FullName, savedDriver.ID, standing.Driver.ID)
					}
				}
			}
			log.Printf("Извлечено пилотов из стендингов: %d", len(driverMap))
			return nil
		}
		log.Printf("Не удалось получить пилотов ни из API, ни из стендингов")
		return nil
	}

	for _, apiDriver := range driversResp.Response {
		// Парсим имя
		nameParts := strings.Fields(apiDriver.Name)
		firstName := nameParts[0]
		lastName := strings.Join(nameParts[1:], " ")

		var birthDate *time.Time
		if apiDriver.Birthdate != nil {
			bd, err := time.Parse("2006-01-02", *apiDriver.Birthdate)
			if err == nil {
				birthDate = &bd
			}
		}

		var teamID *int
		if len(apiDriver.Teams) > 0 {
			if team, ok := teamMap[apiDriver.Teams[0].ID]; ok {
				teamID = &team.ID
			}
		}

		var number *int16
		if apiDriver.Number != nil {
			n := int16(*apiDriver.Number)
			number = &n
		}

		var nationality *string
		if apiDriver.Nationality != "" {
			nationality = &apiDriver.Nationality
		}

		var imageURL *string
		if apiDriver.Image != "" {
			imageURL = &apiDriver.Image
		}

		driver := &models.Driver{
			APIExternalID: &apiDriver.ID,
			FirstName:     firstName,
			LastName:      lastName,
			FullName:      apiDriver.Name,
			Nationality:   nationality,
			BirthDate:     birthDate,
			Number:        number,
			TeamID:        teamID,
			ImageURL:      imageURL,
			CreatedAt:     time.Now(),
		}

		savedDriver, err := u.services.Driver.GetOrCreate(ctx, driver)
		if err != nil {
			log.Printf("Ошибка сохранения пилота %s: %v", driver.FullName, err)
		} else {
			log.Printf("Сохранен пилот: %s (ID: %d, API ID: %d, Nationality: %v, Number: %v, TeamID: %v)",
				savedDriver.FullName, savedDriver.ID, apiDriver.ID, savedDriver.Nationality, savedDriver.Number, savedDriver.TeamID)
		}
	}

	log.Printf("Обновлено команд: %d, пилотов: %d", len(teamsResp.Response), len(driversResp.Response))
	return nil
}

// UpdateRaceResults обновляет результаты гонки
func (u *Updater) UpdateRaceResults(ctx context.Context, raceID int, sessionType string) error {
	log.Printf("Обновление результатов гонки %d (тип: %s)...", raceID, sessionType)

	resultsResp, err := u.apiSportsClient.GetRaceResults(raceID)
	if err != nil {
		return fmt.Errorf("ошибка получения результатов: %w", err)
	}

	_, err = u.services.Race.GetByID(ctx, raceID)
	if err != nil {
		return fmt.Errorf("гонка не найдена: %w", err)
	}

	for _, apiResult := range resultsResp.Response {
		// Находим пилота
		driver, err := u.findDriverByAPIID(ctx, apiResult.Driver.ID)
		if err != nil {
			log.Printf("Пилот не найден: %d", apiResult.Driver.ID)
			continue
		}

		// Находим команду
		team, err := u.findTeamByAPIID(ctx, apiResult.Team.ID)
		if err != nil {
			log.Printf("Команда не найдена: %d", apiResult.Team.ID)
		}

		driverID := driver.ID
		var teamID *int
		if team != nil {
			teamID = &team.ID
		}

		var points *int16
		if apiResult.Points > 0 {
			p := int16(apiResult.Points)
			points = &p
		}

		fastestLap := false
		if apiResult.FastestLap != nil && apiResult.FastestLap.Rank == 1 {
			fastestLap = true
		}

		result := &models.RaceResult{
			RaceID:      raceID,
			Position:    int16(apiResult.Position),
			DriverID:    &driverID,
			TeamID:      teamID,
			Time:        apiResult.Time,
			Points:      points,
			FastestLap:  fastestLap,
			Status:      &apiResult.Status,
			SessionType: sessionType,
			UpdatedAt:   time.Now(),
		}

		if err := u.services.RaceResult.SaveResult(ctx, result); err != nil {
			log.Printf("Ошибка сохранения результата: %v", err)
		}
	}

	log.Printf("Обновлено результатов: %d", len(resultsResp.Response))
	return nil
}

// UpdateQualifyingResults обновляет результаты квалификации
func (u *Updater) UpdateQualifyingResults(ctx context.Context, raceID int) error {
	log.Printf("Обновление результатов квалификации для гонки %d...", raceID)

	resultsResp, err := u.apiSportsClient.GetQualifyingResults(raceID)
	if err != nil {
		return fmt.Errorf("ошибка получения результатов квалификации: %w", err)
	}

	// Находим сессию квалификации
	qualSession, err := u.services.Qualifying.GetLatestForRace(ctx, raceID)
	if err != nil {
		return fmt.Errorf("сессия квалификации не найдена: %w", err)
	}

	for _, apiResult := range resultsResp.Response {
		driver, err := u.findDriverByAPIID(ctx, apiResult.Driver.ID)
		if err != nil {
			continue
		}

		team, _ := u.findTeamByAPIID(ctx, apiResult.Team.ID)
		var teamID *int
		if team != nil {
			teamID = &team.ID
		}

		// Определяем лучшее время
		var qTime *string
		if apiResult.Q3 != nil {
			qTime = apiResult.Q3
		} else if apiResult.Q2 != nil {
			qTime = apiResult.Q2
		} else if apiResult.Q1 != nil {
			qTime = apiResult.Q1
		}

		result := &models.QualifyingResult{
			QualifyingID: qualSession.ID,
			Position:     int16(apiResult.Position),
			DriverID:     driver.ID,
			TeamID:       teamID,
			QTime:        qTime,
			Points:       0,
			CreatedAt:    time.Now(),
		}

		if err := u.services.QualifyingResult.SaveResult(ctx, result); err != nil {
			log.Printf("Ошибка сохранения результата квалификации: %v", err)
		}
	}

	return nil
}

// UpdateStandings обновляет стендинги
func (u *Updater) UpdateStandings(ctx context.Context, seasonID int) error {
	log.Printf("Обновление стендингов для сезона %d...", seasonID)

	// Пытаемся получить данные для запрошенного сезона напрямую
	actualSeasonID := seasonID
	log.Printf("Попытка получить стендинги для сезона %d", seasonID)

	// Стендинги пилотов
	driverStandingsResp, err := u.apiSportsClient.GetDriverStandings(actualSeasonID)
	if err != nil {
		log.Printf("Ошибка получения стендингов пилотов для сезона %d: %v", actualSeasonID, err)
		// Для сезонов 2025+ пробуем fallback на 2024
		if seasonID >= 2025 {
			log.Printf("Пробуем получить стендинги пилотов для сезона 2024 как fallback...")
			driverStandingsResp, err = u.apiSportsClient.GetDriverStandings(2024)
			if err == nil {
				actualSeasonID = 2024
			} else {
				return fmt.Errorf("ошибка получения стендингов пилотов: %w", err)
			}
		} else {
			return fmt.Errorf("ошибка получения стендингов пилотов: %w", err)
		}
	}

	for _, apiStanding := range driverStandingsResp.Response {
		driver, err := u.findDriverByAPIID(ctx, apiStanding.Driver.ID)
		if err != nil {
			continue
		}

		position := int16(apiStanding.Position)
		points := int(apiStanding.Points)

		standing := &models.DriverStanding{
			SeasonID:  seasonID, // Сохраняем оригинальный seasonID
			DriverID:  driver.ID,
			Position:  &position,
			Points:    &points,
			Wins:      int16(apiStanding.Wins),
			UpdatedAt: time.Now(),
		}

		if err := u.services.Standings.UpdateDriverStanding(ctx, standing); err != nil {
			log.Printf("Ошибка обновления стендинга пилота: %v", err)
		}
	}

	// Стендинги команд
	constructorStandingsResp, err := u.apiSportsClient.GetConstructorStandings(seasonID)
	if err != nil {
		log.Printf("Ошибка получения стендингов команд для сезона %d: %v", seasonID, err)
		return fmt.Errorf("ошибка получения стендингов команд: %w", err)
	}

	for _, apiStanding := range constructorStandingsResp.Response {
		team, err := u.findTeamByAPIID(ctx, apiStanding.Team.ID)
		if err != nil {
			continue
		}

		position := int16(apiStanding.Position)
		points := int(apiStanding.Points)

		standing := &models.ConstructorStanding{
			SeasonID:  actualSeasonID,
			TeamID:    team.ID,
			Position:  &position,
			Points:    &points,
			Wins:      int16(apiStanding.Wins),
			UpdatedAt: time.Now(),
		}

		if err := u.services.Standings.UpdateConstructorStanding(ctx, standing); err != nil {
			log.Printf("Ошибка обновления стендинга команды: %v", err)
		}
	}

	log.Println("Стендинги обновлены")
	return nil
}

// Helper functions

func (u *Updater) findDriverByAPIID(ctx context.Context, apiID int) (*models.Driver, error) {
	_ = openf1.Client{} // Используем для будущей интеграции
	// Получаем всех пилотов и ищем по APIExternalID
	// В реальности лучше добавить метод FindByAPIID в репозиторий
	drivers, err := u.services.Driver.GetActiveForSeason(ctx, 2026)
	if err != nil {
		return nil, err
	}

	for _, driver := range drivers {
		if driver.APIExternalID != nil && *driver.APIExternalID == apiID {
			return driver, nil
		}
	}

	return nil, fmt.Errorf("пилот с API ID %d не найден", apiID)
}

func (u *Updater) findTeamByAPIID(ctx context.Context, apiID int) (*models.Team, error) {
	teams, err := u.services.Team.GetActiveForSeason(ctx, 2026)
	if err != nil {
		return nil, err
	}

	for _, team := range teams {
		if team.APIExternalID != nil && *team.APIExternalID == apiID {
			return team, nil
		}
	}

	return nil, fmt.Errorf("команда с API ID %d не найдена", apiID)
}

// extractStatus извлекает строку статуса из interface{}, который может быть строкой или объектом
func extractStatus(status interface{}) string {
	if status == nil {
		return "Scheduled"
	}

	// Если это строка
	if str, ok := status.(string); ok {
		return mapStatus(str)
	}

	// Если это объект с полями long/short
	if statusMap, ok := status.(map[string]interface{}); ok {
		if short, ok := statusMap["short"].(string); ok {
			return mapStatus(short)
		}
		if long, ok := statusMap["long"].(string); ok {
			return mapStatus(long)
		}
	}

	return "Scheduled"
}

func mapStatus(status string) string {
	switch status {
	case "NS", "Scheduled":
		return "Scheduled"
	case "L", "Live":
		return "Live"
	case "C", "Completed":
		return "Completed"
	case "CN", "Cancelled":
		return "Cancelled"
	default:
		return "Scheduled"
	}
}

func convertLaps(laps *int) *int16 {
	if laps == nil {
		return nil
	}
	l := int16(*laps)
	return &l
}

func extractRoundFromCompetition(competitionName string, weekendIndex int) int16 {
	// Используем порядковый номер уик-энда как раунд
	// Уик-энды уже отсортированы по дате, поэтому weekendIndex соответствует порядку в сезоне
	// Можно улучшить, парся название или используя маппинг
	return int16(weekendIndex + 1)
}

func extractQualifyingNumber(qualType string) int16 {
	switch qualType {
	case "1st Qualifying":
		return 1
	case "2nd Qualifying":
		return 2
	case "3rd Qualifying":
		return 3
	default:
		return 1
	}
}
