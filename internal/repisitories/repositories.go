package repisitories

import (
	circuitRepo "f1-analytics/internal/repisitories/circuit"
	driverRepo "f1-analytics/internal/repisitories/driver"
	predictionRepo "f1-analytics/internal/repisitories/prediction"
	qualifyingRepo "f1-analytics/internal/repisitories/qualifying"
	qualifyingResultRepo "f1-analytics/internal/repisitories/qualifyingresult"
	raceRepo "f1-analytics/internal/repisitories/race"
	raceResultRepo "f1-analytics/internal/repisitories/raceresult"
	standingsRepo "f1-analytics/internal/repisitories/standings"
	subscriptionRepo "f1-analytics/internal/repisitories/subscription"
	teamRepo "f1-analytics/internal/repisitories/team"
	userRepo "f1-analytics/internal/repisitories/user"

	"gorm.io/gorm"
)

// Repositories содержит все репозитории приложения
type Repositories struct {
	User             UserRepository
	Race             RaceRepository
	Circuit          CircuitRepository
	Driver           DriverRepository
	Team             TeamRepository
	Prediction       PredictionRepository
	RaceResult       RaceResultRepository
	Qualifying       QualifyingRepository
	QualifyingResult QualifyingResultRepository
	Subscription     SubscriptionRepository
	Standings        StandingsRepository
}

// NewRepositories создает новый экземпляр Repositories со всеми репозиториями
func NewRepositories(db *gorm.DB) *Repositories {
	return &Repositories{
		User:             userRepo.NewRepository(db),
		Race:             raceRepo.NewRepository(db),
		Circuit:          circuitRepo.NewRepository(db),
		Driver:           driverRepo.NewRepository(db),
		Team:             teamRepo.NewRepository(db),
		Prediction:       predictionRepo.NewRepository(db),
		RaceResult:       raceResultRepo.NewRepository(db),
		Qualifying:       qualifyingRepo.NewRepository(db),
		QualifyingResult: qualifyingResultRepo.NewRepository(db),
		Subscription:     subscriptionRepo.NewRepository(db),
		Standings:        standingsRepo.NewRepository(db),
	}
}
