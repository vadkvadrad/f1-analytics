package race

import (
	"context"
	"f1-analytics/internal/models"
	"time"

	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

// NewRepository создает новый экземпляр RaceRepository
func NewRepository(db *gorm.DB) *repository {
	return &repository{db: db}
}

// CreateOrUpdate создает или обновляет гонку
func (r *repository) CreateOrUpdate(ctx context.Context, race *models.Race) error {
	if race.APIExternalID != nil {
		// Ищем существующую гонку по API ID
		var existing models.Race
		err := r.db.WithContext(ctx).Where("api_external_id = ?", *race.APIExternalID).First(&existing).Error
		
		if err == nil {
			// Обновляем существующую запись
			race.ID = existing.ID
			return r.db.WithContext(ctx).Model(&existing).Updates(race).Error
		} else if err == gorm.ErrRecordNotFound {
			// Создаем новую запись
			return r.db.WithContext(ctx).Create(race).Error
		}
		return err
	}
	
	// Если нет API ID, используем season_id и round
	var existing models.Race
	err := r.db.WithContext(ctx).
		Where("season_id = ? AND round = ?", race.SeasonID, race.Round).
		First(&existing).Error
	
	if err == nil {
		race.ID = existing.ID
		return r.db.WithContext(ctx).Model(&existing).Updates(race).Error
	} else if err == gorm.ErrRecordNotFound {
		return r.db.WithContext(ctx).Create(race).Error
	}
	return err
}

// FindByID находит гонку по ID
func (r *repository) FindByID(ctx context.Context, id int) (*models.Race, error) {
	var race models.Race
	err := r.db.WithContext(ctx).First(&race, id).Error
	if err != nil {
		return nil, err
	}
	return &race, nil
}

// FindBySeasonAndRound находит гонку по сезону и раунду
func (r *repository) FindBySeasonAndRound(ctx context.Context, seasonID int, round int) (*models.Race, error) {
	var race models.Race
	err := r.db.WithContext(ctx).
		Where("season_id = ? AND round = ?", seasonID, round).
		First(&race).Error
	if err != nil {
		return nil, err
	}
	return &race, nil
}

// FindUpcoming находит ближайшие гонки
func (r *repository) FindUpcoming(ctx context.Context, limit int) ([]*models.Race, error) {
	var races []*models.Race
	now := time.Now()
	err := r.db.WithContext(ctx).
		Where("date >= ? AND status = ?", now, "Scheduled").
		Order("date ASC").
		Limit(limit).
		Find(&races).Error
	return races, err
}

// FindNextUpcoming находит самую ближайшую гонку
func (r *repository) FindNextUpcoming(ctx context.Context) (*models.Race, error) {
	var race models.Race
	now := time.Now()
	err := r.db.WithContext(ctx).
		Where("date >= ? AND status = ?", now, "Scheduled").
		Order("date ASC").
		First(&race).Error
	if err != nil {
		return nil, err
	}
	return &race, nil
}

// FindByDateRange находит гонки в указанном диапазоне дат
func (r *repository) FindByDateRange(ctx context.Context, from, to time.Time) ([]*models.Race, error) {
	var races []*models.Race
	err := r.db.WithContext(ctx).
		Where("date >= ? AND date <= ?", from, to).
		Order("date ASC").
		Find(&races).Error
	return races, err
}

// FindAllForSeason находит все гонки сезона
func (r *repository) FindAllForSeason(ctx context.Context, seasonID int) ([]*models.Race, error) {
	var races []*models.Race
	err := r.db.WithContext(ctx).
		Where("season_id = ?", seasonID).
		Order("round ASC").
		Find(&races).Error
	return races, err
}

// UpdateStatus обновляет статус гонки
func (r *repository) UpdateStatus(ctx context.Context, raceID int, status string) error {
	return r.db.WithContext(ctx).
		Model(&models.Race{}).
		Where("id = ?", raceID).
		Update("status", status).Error
}

// FindSprintWeekends находит все уик-энды со спринтом для сезона
func (r *repository) FindSprintWeekends(ctx context.Context, seasonID int) ([]*models.Race, error) {
	var races []*models.Race
	err := r.db.WithContext(ctx).
		Where("season_id = ? AND has_sprint = ?", seasonID, true).
		Order("round ASC").
		Find(&races).Error
	return races, err
}

// FindRacesWithSprint находит все гонки со спринтом
func (r *repository) FindRacesWithSprint(ctx context.Context) ([]*models.Race, error) {
	var races []*models.Race
	err := r.db.WithContext(ctx).
		Where("has_sprint = ?", true).
		Order("season_id DESC, round ASC").
		Find(&races).Error
	return races, err
}

// UpdateSprintInfo обновляет информацию о спринте для гонки
func (r *repository) UpdateSprintInfo(ctx context.Context, raceID int, hasSprint bool, sprintDate *time.Time, sprintLaps *int) error {
	updates := map[string]interface{}{
		"has_sprint": hasSprint,
	}
	if sprintDate != nil {
		updates["sprint_date"] = *sprintDate
	} else {
		updates["sprint_date"] = nil
	}
	if sprintLaps != nil {
		updates["sprint_laps"] = *sprintLaps
	} else {
		updates["sprint_laps"] = nil
	}
	if hasSprint {
		updates["event_type"] = "sprint_weekend"
	} else {
		updates["event_type"] = "grand_prix"
	}
	return r.db.WithContext(ctx).
		Model(&models.Race{}).
		Where("id = ?", raceID).
		Updates(updates).Error
}

