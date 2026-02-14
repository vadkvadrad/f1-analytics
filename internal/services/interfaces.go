package services

import (
	"context"
	"f1-analytics/internal/models"
	"time"
)

// UserService — работа с пользователями
type UserService interface {
	GetOrCreate(ctx context.Context, chatID int64, username, firstName, lastName *string) (*models.User, error)
	GetByChatID(ctx context.Context, chatID int64) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	ToggleSubscription(ctx context.Context, chatID int64) (bool, error)
	SetFavoriteDriver(ctx context.Context, chatID int64, driverID int) error
	SetFavoriteTeam(ctx context.Context, chatID int64, teamID int) error
}

// RaceService — работа с гонками
type RaceService interface {
	GetOrCreate(ctx context.Context, race *models.Race) (*models.Race, error)
	GetByID(ctx context.Context, id int) (*models.Race, error)
	GetBySeasonAndRound(ctx context.Context, seasonID int, round int) (*models.Race, error)
	GetUpcoming(ctx context.Context, limit int) ([]*models.Race, error)
	GetNextUpcoming(ctx context.Context) (*models.Race, error)
	GetByDateRange(ctx context.Context, from, to time.Time) ([]*models.Race, error)
	GetAllForSeason(ctx context.Context, seasonID int) ([]*models.Race, error)
	UpdateStatus(ctx context.Context, raceID int, status string) error
	GetSprintWeekends(ctx context.Context, seasonID int) ([]*models.Race, error)
	GetRacesWithSprint(ctx context.Context) ([]*models.Race, error)
	UpdateSprintInfo(ctx context.Context, raceID int, hasSprint bool, sprintDate *time.Time, sprintLaps *int) error
}

// CircuitService — работа с трассами
type CircuitService interface {
	GetOrCreate(ctx context.Context, circuit *models.Circuit) (*models.Circuit, error)
	GetByID(ctx context.Context, id int) (*models.Circuit, error)
	Search(ctx context.Context, query string) ([]*models.Circuit, error)
}

// DriverService — работа с пилотами
type DriverService interface {
	GetOrCreate(ctx context.Context, driver *models.Driver) (*models.Driver, error)
	GetByID(ctx context.Context, id int) (*models.Driver, error)
	GetByName(ctx context.Context, firstName, lastName string) (*models.Driver, error)
	GetActiveForSeason(ctx context.Context, seasonID int) ([]*models.Driver, error)
}

// TeamService — работа с командами
type TeamService interface {
	GetOrCreate(ctx context.Context, team *models.Team) (*models.Team, error)
	GetByID(ctx context.Context, id int) (*models.Team, error)
	GetByName(ctx context.Context, name string) (*models.Team, error)
	GetActiveForSeason(ctx context.Context, seasonID int) ([]*models.Team, error)
}

// PredictionService — работа с прогнозами
type PredictionService interface {
	Create(ctx context.Context, userID int64, raceID, driverID int) (*models.Prediction, error)
	GetByUserAndRace(ctx context.Context, userID int64, raceID int) (*models.Prediction, error)
	GetAllForRace(ctx context.Context, raceID int) ([]*models.Prediction, error)
	GetUserPredictions(ctx context.Context, userID int64, limit int) ([]*models.PredictionWithRace, error)
	ValidatePrediction(ctx context.Context, raceID int) error // проверка, что гонка еще не началась
}

// RaceResultService — работа с результатами гонок
type RaceResultService interface {
	SaveResult(ctx context.Context, result *models.RaceResult) error
	GetByRaceID(ctx context.Context, raceID int) ([]*models.RaceResult, error)
	GetPodium(ctx context.Context, raceID int) ([]*models.RaceResult, error)
	GetWinner(ctx context.Context, raceID int) (*models.RaceResult, error)
	GetSprintResults(ctx context.Context, raceID int) ([]*models.RaceResult, error)
	GetSprintWinner(ctx context.Context, raceID int) (*models.RaceResult, error)
	GetGrandPrixResults(ctx context.Context, raceID int) ([]*models.RaceResult, error)
	SaveResults(ctx context.Context, results []*models.RaceResult) error // массовое сохранение
}

// QualifyingService — работа с квалификациями
type QualifyingService interface {
	CreateSession(ctx context.Context, session *models.QualifyingSession) (*models.QualifyingSession, error)
	GetByRaceAndType(ctx context.Context, raceID int, sessionType string) (*models.QualifyingSession, error)
	GetAllForRace(ctx context.Context, raceID int) ([]*models.QualifyingSession, error)
	GetLatestForRace(ctx context.Context, raceID int) (*models.QualifyingSession, error)
}

// QualifyingResultService — работа с результатами квалификаций
type QualifyingResultService interface {
	SaveResult(ctx context.Context, result *models.QualifyingResult) error
	GetBySessionID(ctx context.Context, sessionID int64) ([]*models.QualifyingResult, error)
	GetTopNBySession(ctx context.Context, sessionID int64, n int) ([]*models.QualifyingResult, error)
	GetPolePosition(ctx context.Context, raceID int, sessionType string) (*models.QualifyingResult, error)
	SaveResults(ctx context.Context, results []*models.QualifyingResult) error // массовое сохранение
}

// SubscriptionService — работа с подписками
type SubscriptionService interface {
	Subscribe(ctx context.Context, userID int64, raceID *int, notify24h, notify1h, notifyLive bool) (*models.Subscription, error)
	Unsubscribe(ctx context.Context, userID int64, raceID *int) error
	GetUserSubscriptions(ctx context.Context, userID int64) ([]*models.Subscription, error)
	GetUsersForNotification(ctx context.Context, raceID int, notifyType string) ([]int64, error)
	ToggleNotification(ctx context.Context, userID int64, raceID *int, notifyType string) error
}

// StandingsService — работа со стендингами
type StandingsService interface {
	UpdateDriverStanding(ctx context.Context, standing *models.DriverStanding) error
	GetDriverStandings(ctx context.Context, seasonID int) ([]*models.DriverStanding, error)
	GetDriverPosition(ctx context.Context, seasonID int, driverID int) (int, error)
	UpdateConstructorStanding(ctx context.Context, standing *models.ConstructorStanding) error
	GetConstructorStandings(ctx context.Context, seasonID int) ([]*models.ConstructorStanding, error)
}

