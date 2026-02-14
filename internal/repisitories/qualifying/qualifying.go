package qualifying

import (
	"context"
	"f1-analytics/internal/models"

	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

// NewRepository создает новый экземпляр QualifyingRepository
func NewRepository(db *gorm.DB) *repository {
	return &repository{db: db}
}

// CreateSession создает новую квалификационную сессию
func (r *repository) CreateSession(ctx context.Context, session *models.QualifyingSession) error {
	return r.db.WithContext(ctx).Create(session).Error
}

// FindByRaceAndType находит квалификационную сессию по гонке и типу
func (r *repository) FindByRaceAndType(ctx context.Context, raceID int, sessionType string) (*models.QualifyingSession, error) {
	var session models.QualifyingSession
	err := r.db.WithContext(ctx).
		Where("race_id = ? AND session_type = ?", raceID, sessionType).
		First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// FindAllForRace находит все квалификационные сессии для гонки
func (r *repository) FindAllForRace(ctx context.Context, raceID int) ([]*models.QualifyingSession, error) {
	var sessions []*models.QualifyingSession
	err := r.db.WithContext(ctx).
		Where("race_id = ?", raceID).
		Order("session_type ASC, session_number ASC").
		Find(&sessions).Error
	return sessions, err
}

// FindLatestForRace находит последнюю квалификацию для гонки (обычно GP Q)
func (r *repository) FindLatestForRace(ctx context.Context, raceID int) (*models.QualifyingSession, error) {
	var session models.QualifyingSession
	err := r.db.WithContext(ctx).
		Where("race_id = ? AND session_type = ?", raceID, "qualifying").
		Order("created_at DESC").
		First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}
