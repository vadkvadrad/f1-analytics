package models

import "time"

// User представляет пользователя бота
type User struct {
	ID               int64     `json:"id" db:"id"`
	TelegramChatID   int64     `json:"telegram_chat_id" db:"telegram_chat_id"`
	TelegramUsername *string   `json:"telegram_username" db:"telegram_username"`
	FirstName        *string   `json:"first_name" db:"first_name"`
	LastName         *string   `json:"last_name" db:"last_name"`
	LanguageCode     string    `json:"language_code" db:"language_code"`
	IsSubscribed     bool      `json:"is_subscribed" db:"is_subscribed"`
	FavoriteDriverID *int      `json:"favorite_driver_id" db:"favorite_driver_id"`
	FavoriteTeamID   *int      `json:"favorite_team_id" db:"favorite_team_id"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

// Season представляет сезон Формулы-1
type Season struct {
	ID        int        `json:"id" db:"id"`
	Name      string     `json:"name" db:"name"`
	StartDate *time.Time `json:"start_date" db:"start_date"`
	EndDate   *time.Time `json:"end_date" db:"end_date"`
	IsCurrent bool       `json:"is_current" db:"is_current"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

// Race представляет гонку (Grand Prix)
type Race struct {
	ID                 int        `json:"id" db:"id"`
	SeasonID           int        `json:"season_id" db:"season_id"`
	Round              int16      `json:"round" db:"round"`
	Name               string     `json:"name" db:"name"`
	OfficialName       *string    `json:"official_name" db:"official_name"`
	CircuitID          *int       `json:"circuit_id" db:"circuit_id"`
	Country            *string    `json:"country" db:"country"`
	Locality           *string    `json:"locality" db:"locality"`
	Date               time.Time  `json:"date" db:"date"`
	Timezone           string     `json:"timezone" db:"timezone"`
	Status             string     `json:"status" db:"status"`
	EventType          string     `json:"event_type" db:"event_type" gorm:"default:'grand_prix'"` // 'grand_prix' | 'sprint_weekend'
	HasSprint          bool       `json:"has_sprint" db:"has_sprint" gorm:"default:false"`
	SprintDate         *time.Time `json:"sprint_date" db:"sprint_date"`
	SprintLaps         *int16     `json:"sprint_laps" db:"sprint_laps"`
	SprintPointsSystem string     `json:"sprint_points_system" db:"sprint_points_system" gorm:"default:'standard'"` // 'standard' (8-1), 'none', etc.
	LapsPlanned        *int16     `json:"laps_planned" db:"laps_planned"`
	APIExternalID      *int       `json:"api_external_id" db:"api_external_id"`
	UpdatedAt          time.Time  `json:"updated_at" db:"updated_at"`
}

// Circuit представляет трассу
type Circuit struct {
	ID            int       `json:"id" db:"id"`
	APIExternalID *int      `json:"api_external_id" db:"api_external_id"`
	Name          string    `json:"name" db:"name"`
	Locality      *string   `json:"locality" db:"locality"`
	Country       *string   `json:"country" db:"country"`
	Timezone      *string   `json:"timezone" db:"timezone"`
	LengthKm      *float64  `json:"length_km" db:"length_km"`
	Turns         *int16    `json:"turns" db:"turns"`
	FirstGPYear   *int16    `json:"first_gp_year" db:"first_gp_year"`
	WikiURL       *string   `json:"wiki_url" db:"wiki_url"`
	ImageURL      *string   `json:"image_url" db:"image_url"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

// Driver представляет пилота
type Driver struct {
	ID            int        `json:"id" db:"id"`
	APIExternalID *int       `json:"api_external_id" db:"api_external_id"`
	FirstName     string     `json:"first_name" db:"first_name"`
	LastName      string     `json:"last_name" db:"last_name"`
	FullName      string     `json:"full_name" db:"full_name"`
	Nationality   *string    `json:"nationality" db:"nationality"`
	BirthDate     *time.Time `json:"birth_date" db:"birth_date"`
	Number        *int16     `json:"number" db:"number"`
	TeamID        *int       `json:"team_id" db:"team_id"`
	ImageURL      *string    `json:"image_url" db:"image_url"`
	WikiURL       *string    `json:"wiki_url" db:"wiki_url"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
}

// Team представляет команду (конструктор)
type Team struct {
	ID            int       `json:"id" db:"id"`
	APIExternalID *int      `json:"api_external_id" db:"api_external_id"`
	Name          string    `json:"name" db:"name"`
	Nationality   *string   `json:"nationality" db:"nationality"`
	Base          *string   `json:"base" db:"base"`
	ImageURL      *string   `json:"image_url" db:"image_url"`
	WikiURL       *string   `json:"wiki_url" db:"wiki_url"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

// Prediction представляет прогноз пользователя на победителя гонки
type Prediction struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	RaceID    int       `json:"race_id" db:"race_id"`
	DriverID  int       `json:"driver_id" db:"driver_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// PredictionWithRace представляет прогноз с информацией о гонке
type PredictionWithRace struct {
	Prediction
	Race *Race `json:"race,omitempty"`
}

// RaceResult представляет результат гонки для конкретного пилота
type RaceResult struct {
	ID          int64      `json:"id" db:"id"`
	RaceID      int        `json:"race_id" db:"race_id"`
	Position    int16      `json:"position" db:"position"`
	DriverID    *int       `json:"driver_id" db:"driver_id"`
	TeamID      *int       `json:"team_id" db:"team_id"`
	Time        *string    `json:"time" db:"time"`
	Points      *int16     `json:"points" db:"points"`
	FastestLap  bool       `json:"fastest_lap" db:"fastest_lap"`
	Status      *string    `json:"status" db:"status"`
	SessionType string     `json:"session_type" db:"session_type" gorm:"default:'grand_prix'"` // 'grand_prix' | 'sprint'
	SessionDate *time.Time `json:"session_date" db:"session_date"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// Subscription представляет подписку пользователя на уведомления о гонке
type Subscription struct {
	ID         int64     `json:"id" db:"id"`
	UserID     int64     `json:"user_id" db:"user_id"`
	RaceID     *int      `json:"race_id" db:"race_id"` // NULL = все гонки
	Notify24h  bool      `json:"notify_24h" db:"notify_24h"`
	Notify1h   bool      `json:"notify_1h" db:"notify_1h"`
	NotifyLive bool      `json:"notify_live" db:"notify_live"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// DriverStanding представляет позицию пилота в чемпионате
type DriverStanding struct {
	ID        int       `json:"id" db:"id"`
	SeasonID  int       `json:"season_id" db:"season_id"`
	DriverID  int       `json:"driver_id" db:"driver_id"`
	Position  *int16    `json:"position" db:"position"`
	Points    *int      `json:"points" db:"points"`
	Wins      int16     `json:"wins" db:"wins"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// ConstructorStanding представляет позицию команды в чемпионате
type ConstructorStanding struct {
	ID        int       `json:"id" db:"id"`
	SeasonID  int       `json:"season_id" db:"season_id"`
	TeamID    int       `json:"team_id" db:"team_id"`
	Position  *int16    `json:"position" db:"position"`
	Points    *int      `json:"points" db:"points"`
	Wins      int16     `json:"wins" db:"wins"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// NotificationLog представляет лог отправленного уведомления
type NotificationLog struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	RaceID    *int      `json:"race_id" db:"race_id"`
	Type      *string   `json:"type" db:"type"` // '24h', '1h', 'live_update', 'result'
	SentAt    time.Time `json:"sent_at" db:"sent_at"`
	MessageID *int64    `json:"message_id" db:"message_id"`
}

// QualifyingSession представляет квалификационную сессию
type QualifyingSession struct {
	ID               int64      `json:"id" db:"id"`
	RaceID           int        `json:"race_id" db:"race_id"`
	SessionType      string     `json:"session_type" db:"session_type"`                      // 'qualifying' (GP) | 'sprint_qualifying' (SQ)
	SessionNumber    int16      `json:"session_number" db:"session_number" gorm:"default:1"` // 1 = Q1/SQ1, 2 = Q2/SQ2, 3 = Q3/SQ3
	Date             *time.Time `json:"date" db:"date"`
	AirTemperature   *float64   `json:"air_temperature" db:"air_temperature"`
	TrackTemperature *float64   `json:"track_temperature" db:"track_temperature"`
	Weather          *string    `json:"weather" db:"weather"`
	APIExternalID    *string    `json:"api_external_id" db:"api_external_id"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
}

// QualifyingResult представляет результат квалификации для конкретного пилота
type QualifyingResult struct {
	ID           int64     `json:"id" db:"id"`
	QualifyingID int64     `json:"qualifying_id" db:"qualifying_id"`
	Position     int16     `json:"position" db:"position"`
	DriverID     int       `json:"driver_id" db:"driver_id"`
	TeamID       *int      `json:"team_id" db:"team_id"`
	QTime        *string   `json:"q_time" db:"q_time"` // '1:23.456' или 'Q1: 1:24.789'
	Gap          *string   `json:"gap" db:"gap"`       // '+0.345' или '+1.2'
	LapNumber    *int16    `json:"lap_number" db:"lap_number"`
	TyreCompound *string   `json:"tyre_compound" db:"tyre_compound"` // 'Soft', 'Medium', 'Hard'
	Points       int16     `json:"points" db:"points" gorm:"default:0"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}
