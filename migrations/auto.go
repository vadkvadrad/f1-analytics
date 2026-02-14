package migrations

import (
	"f1-analytics/internal/models"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// InitDB инициализирует соединение с БД и выполняет авто-миграцию
func InitDB(dsn string) *gorm.DB {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Не удалось подключиться к БД: %v", err)
	}

	// Автоматическая миграция моделей
	err = db.AutoMigrate(
		&models.User{},
		&models.Season{},
		&models.Race{},
		&models.Circuit{},
		&models.Driver{},
		&models.Team{},
		&models.Prediction{},
		&models.RaceResult{},
		&models.Subscription{},
		&models.DriverStanding{},
		&models.ConstructorStanding{},
		&models.NotificationLog{},
		&models.QualifyingSession{},
		&models.QualifyingResult{},
	)
	if err != nil {
		log.Fatalf("Ошибка миграции: %v", err)
	}

	log.Println("Таблицы успешно созданы/обновлены.")
	return db
}

func ConnectDB(dsn string) *gorm.DB {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Не удалось подключиться к БД: %v", err)
	}
	return db
}
