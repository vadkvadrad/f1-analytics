package circuit

import (
	"context"
	"f1-analytics/internal/models"
	"strings"

	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

// NewRepository создает новый экземпляр CircuitRepository
func NewRepository(db *gorm.DB) *repository {
	return &repository{db: db}
}

// CreateOrUpdate создает или обновляет трассу
func (r *repository) CreateOrUpdate(ctx context.Context, circuit *models.Circuit) error {
	if circuit.APIExternalID == nil {
		return r.db.WithContext(ctx).Create(circuit).Error
	}

	// Ищем существующую трассу по API ID
	var existing models.Circuit
	err := r.db.WithContext(ctx).Where("api_external_id = ?", *circuit.APIExternalID).First(&existing).Error
	
	if err == nil {
		// Обновляем существующую запись - используем Select для обновления всех полей, включая NULL
		circuit.ID = existing.ID
		circuit.CreatedAt = existing.CreatedAt // Сохраняем оригинальную дату создания
		// Используем Updates с Select для обновления всех полей, включая NULL значения
		return r.db.WithContext(ctx).Model(&existing).
			Select("name", "locality", "country", "timezone", "length_km", "turns", "first_gp_year", "wiki_url", "image_url", "updated_at").
			Updates(circuit).Error
	} else if err == gorm.ErrRecordNotFound {
		// Создаем новую запись
		return r.db.WithContext(ctx).Create(circuit).Error
	}
	return err
}

// FindByID находит трассу по ID
func (r *repository) FindByID(ctx context.Context, id int) (*models.Circuit, error) {
	var circuit models.Circuit
	err := r.db.WithContext(ctx).First(&circuit, id).Error
	if err != nil {
		return nil, err
	}
	return &circuit, nil
}

// FindByNameOrLocation находит трассы по имени или локации
func (r *repository) FindByNameOrLocation(ctx context.Context, query string) ([]*models.Circuit, error) {
	var circuits []*models.Circuit
	searchPattern := "%" + strings.ToLower(query) + "%"
	err := r.db.WithContext(ctx).
		Where("LOWER(name) LIKE ? OR LOWER(locality) LIKE ? OR LOWER(country) LIKE ?",
			searchPattern, searchPattern, searchPattern).
		Find(&circuits).Error
	return circuits, err
}

