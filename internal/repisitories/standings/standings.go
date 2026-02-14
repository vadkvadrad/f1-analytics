package standings

import (
	"context"
	"f1-analytics/internal/models"

	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

// NewRepository создает новый экземпляр StandingsRepository
func NewRepository(db *gorm.DB) *repository {
	return &repository{db: db}
}

// UpsertDriverStanding создает или обновляет позицию пилота в чемпионате
func (r *repository) UpsertDriverStanding(ctx context.Context, standing *models.DriverStanding) error {
	return r.db.WithContext(ctx).
		Where("season_id = ? AND driver_id = ?", standing.SeasonID, standing.DriverID).
		Assign(*standing).
		FirstOrCreate(standing).Error
}

// FindDriverStandings находит все позиции пилотов в чемпионате
func (r *repository) FindDriverStandings(ctx context.Context, seasonID int) ([]*models.DriverStanding, error) {
	var standings []*models.DriverStanding
	err := r.db.WithContext(ctx).
		Where("season_id = ?", seasonID).
		Order("position ASC").
		Find(&standings).Error
	return standings, err
}

// FindDriverPosition находит позицию конкретного пилота в чемпионате
func (r *repository) FindDriverPosition(ctx context.Context, seasonID int, driverID int) (int, error) {
	var standing models.DriverStanding
	err := r.db.WithContext(ctx).
		Where("season_id = ? AND driver_id = ?", seasonID, driverID).
		First(&standing).Error
	if err != nil {
		return 0, err
	}
	if standing.Position == nil {
		return 0, nil
	}
	return int(*standing.Position), nil
}

// UpsertConstructorStanding создает или обновляет позицию команды в чемпионате
func (r *repository) UpsertConstructorStanding(ctx context.Context, standing *models.ConstructorStanding) error {
	return r.db.WithContext(ctx).
		Where("season_id = ? AND team_id = ?", standing.SeasonID, standing.TeamID).
		Assign(*standing).
		FirstOrCreate(standing).Error
}

// FindConstructorStandings находит все позиции команд в чемпионате
func (r *repository) FindConstructorStandings(ctx context.Context, seasonID int) ([]*models.ConstructorStanding, error) {
	var standings []*models.ConstructorStanding
	err := r.db.WithContext(ctx).
		Where("season_id = ?", seasonID).
		Order("position ASC").
		Find(&standings).Error
	return standings, err
}

