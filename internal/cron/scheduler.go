package cron

import (
	"context"
	"f1-analytics/internal/services/updater"
	"log"
	"time"

	cronv3 "github.com/robfig/cron/v3"
)

type Scheduler struct {
	updater *updater.Updater
	cron    *cronv3.Cron
	ctx     context.Context
	cancel  context.CancelFunc
}

// NewScheduler создает новый планировщик задач
func NewScheduler(updater *updater.Updater) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())
	return &Scheduler{
		updater: updater,
		cron:    cronv3.New(cronv3.WithSeconds()),
		ctx:     ctx,
		cancel:  cancel,
	}
}

// Start запускает планировщик
func (s *Scheduler) Start() {
	// Обновление расписания каждые 6 часов
	_, _ = s.cron.AddFunc("0 0 */6 * * *", func() {
		log.Println("Cron: Обновление расписания...")
		if err := s.updater.UpdateRacesAndCircuits(s.ctx, time.Now().Year()); err != nil {
			log.Printf("Ошибка обновления расписания: %v", err)
		}
	})

	// Обновление пилотов и команд раз в сутки
	_, _ = s.cron.AddFunc("0 0 2 * * *", func() {
		log.Println("Cron: Обновление пилотов и команд...")
		if err := s.updater.UpdateDriversAndTeams(s.ctx, time.Now().Year()); err != nil {
			log.Printf("Ошибка обновления пилотов и команд: %v", err)
		}
	})

	// Обновление стендингов каждые 12 часов
	_, _ = s.cron.AddFunc("0 0 */12 * * *", func() {
		log.Println("Cron: Обновление стендингов...")
		if err := s.updater.UpdateStandings(s.ctx, time.Now().Year()); err != nil {
			log.Printf("Ошибка обновления стендингов: %v", err)
		}
	})

	// Проверка завершенных гонок каждые 30 минут
	_, _ = s.cron.AddFunc("0 */30 * * * *", func() {
		s.checkAndUpdateCompletedRaces()
	})

	s.cron.Start()
	log.Println("Cron планировщик запущен")
}

// Stop останавливает планировщик
func (s *Scheduler) Stop() {
	s.cancel()
	s.cron.Stop()
	log.Println("Cron планировщик остановлен")
}

// checkAndUpdateCompletedRaces проверяет и обновляет результаты завершенных гонок
func (s *Scheduler) checkAndUpdateCompletedRaces() {
	// TODO: Реализовать проверку завершенных гонок
	// Получить список гонок со статусом "Live" или "Scheduled", проверить их статус
	// Если завершены - обновить результаты
}
