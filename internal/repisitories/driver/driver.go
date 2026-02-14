package driver

import (
	"context"
	"f1-analytics/internal/models"

	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

// NewRepository создает новый экземпляр DriverRepository
func NewRepository(db *gorm.DB) *repository {
	return &repository{db: db}
}

// CreateOrUpdate создает или обновляет пилота
func (r *repository) CreateOrUpdate(ctx context.Context, driver *models.Driver) error {
	if driver.APIExternalID == nil {
		return r.db.WithContext(ctx).Create(driver).Error
	}

	// Ищем существующего пилота по API ID
	var existing models.Driver
	err := r.db.WithContext(ctx).Where("api_external_id = ?", *driver.APIExternalID).First(&existing).Error
	
	if err == nil {
		// Обновляем существующую запись
		driver.ID = existing.ID
		driver.CreatedAt = existing.CreatedAt // Сохраняем оригинальную дату создания
		// Используем Select("*") чтобы обновить все поля, включая NULL значения
		return r.db.WithContext(ctx).Model(&existing).Select("*").Updates(driver).Error
	} else if err == gorm.ErrRecordNotFound {
		// Создаем новую запись
		return r.db.WithContext(ctx).Create(driver).Error
	}
	return err
}

// FindByID находит пилота по ID
func (r *repository) FindByID(ctx context.Context, id int) (*models.Driver, error) {
	var driver models.Driver
	err := r.db.WithContext(ctx).First(&driver, id).Error
	if err != nil {
		return nil, err
	}
	return &driver, nil
}

// FindByName находит пилота по имени и фамилии
func (r *repository) FindByName(ctx context.Context, firstName, lastName string) (*models.Driver, error) {
	var driver models.Driver
	err := r.db.WithContext(ctx).
		Where("first_name = ? AND last_name = ?", firstName, lastName).
		First(&driver).Error
	if err != nil {
		return nil, err
	}
	return &driver, nil
}

// FindAllActive находит всех активных пилотов для сезона
func (r *repository) FindAllActive(ctx context.Context, seasonID int) ([]*models.Driver, error) {
	var drivers []*models.Driver
	
	// Сначала пробуем найти через стендинги (более надежный способ)
	err := r.db.WithContext(ctx).
		Joins("INNER JOIN driver_standings ON driver_standings.driver_id = drivers.id").
		Where("driver_standings.season_id = ?", seasonID).
		Group("drivers.id").
		Find(&drivers).Error
	
	// Если через стендинги не нашли, пробуем через результаты гонок
	if err != nil || len(drivers) == 0 {
		err = r.db.WithContext(ctx).
			Joins("INNER JOIN race_results ON race_results.driver_id = drivers.id").
			Joins("INNER JOIN races ON races.id = race_results.race_id").
			Where("races.season_id = ?", seasonID).
			Group("drivers.id").
			Find(&drivers).Error
	}
	
	// Если все еще не нашли, просто возвращаем всех пилотов (fallback)
	if err != nil || len(drivers) == 0 {
		err = r.db.WithContext(ctx).Find(&drivers).Error
	}
	
	return drivers, err
}

