package team

import (
	"context"
	"f1-analytics/internal/models"

	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

// NewRepository создает новый экземпляр TeamRepository
func NewRepository(db *gorm.DB) *repository {
	return &repository{db: db}
}

// CreateOrUpdate создает или обновляет команду
func (r *repository) CreateOrUpdate(ctx context.Context, team *models.Team) error {
	if team.APIExternalID == nil {
		return r.db.WithContext(ctx).Create(team).Error
	}

	// Ищем существующую команду по API ID
	var existing models.Team
	err := r.db.WithContext(ctx).Where("api_external_id = ?", *team.APIExternalID).First(&existing).Error
	
	if err == nil {
		// Обновляем существующую запись
		team.ID = existing.ID
		team.CreatedAt = existing.CreatedAt // Сохраняем оригинальную дату создания
		return r.db.WithContext(ctx).Model(&existing).Updates(team).Error
	} else if err == gorm.ErrRecordNotFound {
		// Создаем новую запись
		return r.db.WithContext(ctx).Create(team).Error
	}
	return err
}

// FindByID находит команду по ID
func (r *repository) FindByID(ctx context.Context, id int) (*models.Team, error) {
	var team models.Team
	err := r.db.WithContext(ctx).First(&team, id).Error
	if err != nil {
		return nil, err
	}
	return &team, nil
}

// FindByName находит команду по имени
func (r *repository) FindByName(ctx context.Context, name string) (*models.Team, error) {
	var team models.Team
	err := r.db.WithContext(ctx).
		Where("name = ?", name).
		First(&team).Error
	if err != nil {
		return nil, err
	}
	return &team, nil
}

// FindAllActive находит все активные команды для сезона
func (r *repository) FindAllActive(ctx context.Context, seasonID int) ([]*models.Team, error) {
	var teams []*models.Team
	
	// Сначала пробуем найти через стендинги (более надежный способ)
	err := r.db.WithContext(ctx).
		Joins("INNER JOIN constructor_standings ON constructor_standings.team_id = teams.id").
		Where("constructor_standings.season_id = ?", seasonID).
		Group("teams.id").
		Find(&teams).Error
	
	// Если через стендинги не нашли, пробуем через результаты гонок
	if err != nil || len(teams) == 0 {
		err = r.db.WithContext(ctx).
			Joins("INNER JOIN race_results ON race_results.team_id = teams.id").
			Joins("INNER JOIN races ON races.id = race_results.race_id").
			Where("races.season_id = ?", seasonID).
			Group("teams.id").
			Find(&teams).Error
	}
	
	// Если все еще не нашли, просто возвращаем все команды (fallback)
	if err != nil || len(teams) == 0 {
		err = r.db.WithContext(ctx).Find(&teams).Error
	}
	
	return teams, err
}

