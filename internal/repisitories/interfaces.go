package repisitories

import (
	"context"
	"time"

	"f1-analytics/internal/models"
)

// UserRepository — работа с пользователями бота
type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	FindByChatID(ctx context.Context, chatID int64) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	SetSubscription(ctx context.Context, chatID int64, subscribed bool) error
	SetFavoriteDriver(ctx context.Context, chatID int64, driverID int) error
	SetFavoriteTeam(ctx context.Context, chatID int64, teamID int) error
}

// RaceRepository — гонки, расписание
type RaceRepository interface {
	CreateOrUpdate(ctx context.Context, race *models.Race) error
	FindByID(ctx context.Context, id int) (*models.Race, error)
	FindBySeasonAndRound(ctx context.Context, seasonID int, round int) (*models.Race, error)
	FindUpcoming(ctx context.Context, limit int) ([]*models.Race, error) // ближайшие гонки
	FindNextUpcoming(ctx context.Context) (*models.Race, error)          // самая ближайшая
	FindByDateRange(ctx context.Context, from, to time.Time) ([]*models.Race, error)
	FindAllForSeason(ctx context.Context, seasonID int) ([]*models.Race, error)
	UpdateStatus(ctx context.Context, raceID int, status string) error
	// Методы для спринтов
	FindSprintWeekends(ctx context.Context, seasonID int) ([]*models.Race, error) // все уик-энды со спринтом
	FindRacesWithSprint(ctx context.Context) ([]*models.Race, error)
	UpdateSprintInfo(ctx context.Context, raceID int, hasSprint bool, sprintDate *time.Time, sprintLaps *int) error
}

// CircuitRepository — трассы
type CircuitRepository interface {
	CreateOrUpdate(ctx context.Context, circuit *models.Circuit) error
	FindByID(ctx context.Context, id int) (*models.Circuit, error)
	FindByNameOrLocation(ctx context.Context, query string) ([]*models.Circuit, error)
}

// DriverRepository — пилоты
type DriverRepository interface {
	CreateOrUpdate(ctx context.Context, driver *models.Driver) error
	FindByID(ctx context.Context, id int) (*models.Driver, error)
	FindByName(ctx context.Context, firstName, lastName string) (*models.Driver, error)
	FindAllActive(ctx context.Context, seasonID int) ([]*models.Driver, error)
}

// TeamRepository — команды
type TeamRepository interface {
	CreateOrUpdate(ctx context.Context, team *models.Team) error
	FindByID(ctx context.Context, id int) (*models.Team, error)
	FindByName(ctx context.Context, name string) (*models.Team, error)
	FindAllActive(ctx context.Context, seasonID int) ([]*models.Team, error)
}

// PredictionRepository — прогнозы пользователей
type PredictionRepository interface {
	Create(ctx context.Context, pred *models.Prediction) error
	FindByUserAndRace(ctx context.Context, userID int64, raceID int) (*models.Prediction, error)
	FindAllForRace(ctx context.Context, raceID int) ([]*models.Prediction, error)
	FindUserPredictions(ctx context.Context, userID int64, limit int) ([]*models.PredictionWithRace, error)
}

// RaceResultRepository — результаты гонок
type RaceResultRepository interface {
	CreateOrUpdate(ctx context.Context, result *models.RaceResult) error
	FindByRaceID(ctx context.Context, raceID int) ([]*models.RaceResult, error)
	FindPodium(ctx context.Context, raceID int) ([]*models.RaceResult, error) // топ-3
	FindWinner(ctx context.Context, raceID int) (*models.RaceResult, error)
	// Методы для спринта
	FindSprintResults(ctx context.Context, raceID int) ([]*models.RaceResult, error)
	FindSprintWinner(ctx context.Context, raceID int) (*models.RaceResult, error)
	FindGrandPrixResults(ctx context.Context, raceID int) ([]*models.RaceResult, error)
}

// QualifyingRepository — квалификационные сессии
type QualifyingRepository interface {
	CreateSession(ctx context.Context, session *models.QualifyingSession) error
	FindByRaceAndType(ctx context.Context, raceID int, sessionType string) (*models.QualifyingSession, error)
	FindAllForRace(ctx context.Context, raceID int) ([]*models.QualifyingSession, error)
	FindLatestForRace(ctx context.Context, raceID int) (*models.QualifyingSession, error) // последняя квалификация (обычно GP Q)
}

// QualifyingResultRepository — результаты квалификаций
type QualifyingResultRepository interface {
	CreateOrUpdate(ctx context.Context, result *models.QualifyingResult) error
	FindBySessionID(ctx context.Context, sessionID int64) ([]*models.QualifyingResult, error)
	FindTopNBySession(ctx context.Context, sessionID int64, n int) ([]*models.QualifyingResult, error) // топ-10, топ-3 и т.д.
	FindPolePosition(ctx context.Context, raceID int, sessionType string) (*models.QualifyingResult, error)
}

// SubscriptionRepository — подписки на уведомления
type SubscriptionRepository interface {
	CreateOrUpdate(ctx context.Context, sub *models.Subscription) error
	FindUsersForNotification(ctx context.Context, raceID int, notifyType string) ([]int64, error)
	// notifyType может быть: "24h", "1h", "live", "result"
	FindUserSubscriptions(ctx context.Context, userID int64) ([]*models.Subscription, error)
}

// StandingsRepository — кэш стендингов (драйверы и конструкторы)
type StandingsRepository interface {
	// Driver standings
	UpsertDriverStanding(ctx context.Context, standing *models.DriverStanding) error
	FindDriverStandings(ctx context.Context, seasonID int) ([]*models.DriverStanding, error)
	FindDriverPosition(ctx context.Context, seasonID int, driverID int) (int, error)

	// Constructor standings
	UpsertConstructorStanding(ctx context.Context, standing *models.ConstructorStanding) error
	FindConstructorStandings(ctx context.Context, seasonID int) ([]*models.ConstructorStanding, error)
}
