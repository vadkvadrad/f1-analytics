package main

import (
	"context"
	"f1-analytics/internal/api/http"
	"f1-analytics/internal/bot"
	"f1-analytics/internal/config"
	"f1-analytics/internal/cron"
	"f1-analytics/internal/models"
	"f1-analytics/internal/repisitories"
	"f1-analytics/internal/services"
	"f1-analytics/internal/services/updater"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Загружаем конфигурацию
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	// Подключаемся к БД
	db, err := gorm.Open(postgres.Open(cfg.Db.Dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}

	// Запускаем миграции
	log.Println("Запуск миграций...")
	if err := runMigrations(db); err != nil {
		log.Fatalf("Ошибка при выполнении миграций: %v", err)
	}
	log.Println("Миграции выполнены успешно")

	// Инициализируем репозитории
	repos := repisitories.NewRepositories(db)

	// Инициализируем сервисы
	svc := services.NewServices(repos)

	// Создаем updater
	dataUpdater := updater.NewUpdater(cfg.APISports.APIKey, svc, db)

	// Создаем и запускаем HTTP API сервер
	port, err := strconv.Atoi(cfg.App.Port)
	if err != nil {
		port = 8081
		log.Printf("Неверный порт в конфиге, используем 8081")
	}
	httpServer := http.NewServer(port, dataUpdater)
	go func() {
		if err := httpServer.Start(); err != nil && err != http.ErrServerClosed {
			log.Printf("Ошибка запуска HTTP сервера: %v", err)
		}
	}()

	// Создаем и запускаем cron-планировщик
	scheduler := cron.NewScheduler(dataUpdater)
	scheduler.Start()
	defer scheduler.Stop()

	// Создаем бота
	telegramBot, err := bot.NewBot(cfg.Tg.Token, svc, cfg.APISports.APIKey, cfg.AdminIDs, db)
	if err != nil {
		log.Fatalf("Ошибка создания бота: %v", err)
	}

	// Создаем контекст с отменой
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Обрабатываем сигналы для graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Получен сигнал завершения, останавливаем сервисы...")
		
		// Останавливаем HTTP сервер
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.Printf("Ошибка остановки HTTP сервера: %v", err)
		}
		
		cancel()
	}()

	// Запускаем бота
	log.Println("Бот запущен...")
	if err := telegramBot.Start(ctx); err != nil {
		log.Fatalf("Ошибка запуска бота: %v", err)
	}
}

// runMigrations выполняет миграции базы данных
func runMigrations(db *gorm.DB) error {
	return db.AutoMigrate(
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
}

