package services

import (
	"f1-analytics/internal/repisitories"
	"f1-analytics/internal/services/circuit"
	"f1-analytics/internal/services/driver"
	"f1-analytics/internal/services/prediction"
	"f1-analytics/internal/services/qualifying"
	"f1-analytics/internal/services/qualifyingresult"
	"f1-analytics/internal/services/race"
	"f1-analytics/internal/services/raceresult"
	"f1-analytics/internal/services/standings"
	"f1-analytics/internal/services/subscription"
	"f1-analytics/internal/services/team"
	"f1-analytics/internal/services/user"
)

// Services содержит все сервисы приложения
type Services struct {
	User             UserService
	Race             RaceService
	Circuit          CircuitService
	Driver           DriverService
	Team             TeamService
	Prediction       PredictionService
	RaceResult       RaceResultService
	Qualifying       QualifyingService
	QualifyingResult QualifyingResultService
	Subscription     SubscriptionService
	Standings        StandingsService
}

// NewServices создает новый экземпляр Services со всеми сервисами
func NewServices(repos *repisitories.Repositories) *Services {
	return &Services{
		User:             user.NewService(repos.User),
		Race:             race.NewService(repos.Race),
		Circuit:          circuit.NewService(repos.Circuit),
		Driver:           driver.NewService(repos.Driver),
		Team:             team.NewService(repos.Team),
		Prediction:       prediction.NewService(repos.Prediction, repos.Race),
		RaceResult:       raceresult.NewService(repos.RaceResult),
		Qualifying:       qualifying.NewService(repos.Qualifying),
		QualifyingResult: qualifyingresult.NewService(repos.QualifyingResult),
		Subscription:     subscription.NewService(repos.Subscription),
		Standings:        standings.NewService(repos.Standings),
	}
}
