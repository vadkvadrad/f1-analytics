package config

import (
	"errors"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	App       AppConfig
	Db        DbConfig
	Tg        TelegramCongig
	APISports APISportsConfig
	AdminIDs  []int64
}

type DbConfig struct {
	Dsn string
}

type AppConfig struct {
	Port      string
	ParsePath string
}

type TelegramCongig struct {
	Token string
}

type APISportsConfig struct {
	APIKey string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("Файл .env не найден — используем переменные окружения")
	}

	// Парсим список админов (через запятую)
	adminIDsStr := getEnv("ADMIN_IDS", "")
	var adminIDs []int64
	if adminIDsStr != "" {
		parts := strings.Split(adminIDsStr, ",")
		for _, part := range parts {
			if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil {
				adminIDs = append(adminIDs, id)
			}
		}
	}

	config := &Config{
		App: AppConfig{
			Port:      getEnv("PORT", "8081"),
			ParsePath: getEnv("LOG_PATH", ""),
		},
		Db: DbConfig{
			Dsn: getEnv("DATABASE_URL", ""),
		},
		Tg: TelegramCongig{
			Token: getEnv("TG_TOKEN", ""),
		},
		APISports: APISportsConfig{
			APIKey: getEnv("API_SPORTS_KEY", ""),
		},
		AdminIDs: adminIDs,
	}

	if err := config.validate(); err != nil {
		return nil, err
	}

	return config, nil
}

func (c *Config) validate() error {
	if c.Db.Dsn == "" {
		return errors.New("DSN is required")
	}
	return nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
