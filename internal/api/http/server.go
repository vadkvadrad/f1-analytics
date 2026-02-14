package http

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"f1-analytics/internal/services/updater"
)

var ErrServerClosed = errors.New("server closed")

// Server представляет HTTP сервер для API
type Server struct {
	server  *http.Server
	handlers *Handlers
}

// NewServer создает новый HTTP сервер
func NewServer(port int, updater *updater.Updater) *Server {
	handlers := NewHandlers(updater)

	mux := http.NewServeMux()
	
	// API endpoints для обновления
	mux.HandleFunc("/api/update/full", handlers.UpdateFull)
	mux.HandleFunc("/api/logs", handlers.GetLogs)
	mux.HandleFunc("/api/status", handlers.GetStatus)
	
	// API endpoints для получения данных
	mux.HandleFunc("/api/data/seasons", handlers.GetSeasons)
	mux.HandleFunc("/api/data/races", handlers.GetRaces)
	mux.HandleFunc("/api/data/circuits", handlers.GetCircuits)
	mux.HandleFunc("/api/data/drivers", handlers.GetDrivers)
	mux.HandleFunc("/api/data/teams", handlers.GetTeams)
	mux.HandleFunc("/api/data/race-results", handlers.GetRaceResults)
	mux.HandleFunc("/api/data/driver-standings", handlers.GetDriverStandings)
	mux.HandleFunc("/api/data/constructor-standings", handlers.GetConstructorStandings)
	mux.HandleFunc("/api/data/users", handlers.GetUsers)
	mux.HandleFunc("/api/data/predictions", handlers.GetPredictions)
	mux.HandleFunc("/api/data/subscriptions", handlers.GetSubscriptions)
	mux.HandleFunc("/api/data/qualifying-sessions", handlers.GetQualifyingSessions)
	mux.HandleFunc("/api/data/qualifying-results", handlers.GetQualifyingResults)
	mux.HandleFunc("/api/data/notification-logs", handlers.GetNotificationLogs)
	
	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{
		server:  server,
		handlers: handlers,
	}
}

// Start запускает HTTP сервер
func (s *Server) Start() error {
	log.Printf("HTTP API сервер запущен на порту %s", s.server.Addr)
	err := s.server.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		return err
	}
	if err == http.ErrServerClosed {
		return ErrServerClosed
	}
	return nil
}

// Shutdown останавливает HTTP сервер
func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

