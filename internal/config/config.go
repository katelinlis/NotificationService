package config

import (
	"os"
	"strconv"

	"github.com/redis/go-redis/v9"
)

type PostgresConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}

type Config struct {
	Redis          redis.Options
	Broker         []string
	PushFCMKey     string
	UserServiceURL string
	Postgres       PostgresConfig
}

func Load() *Config {
	// Определяем окружение
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	// Локальная разработка
	if env == "development" || env == "local" {
		return &Config{
			Redis: redis.Options{
				Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
				Password: getEnv("REDIS_PASSWORD", ""),
				DB:       getEnvAsInt("REDIS_DB", 0),
			},
			Broker:     []string{getEnv("KAFKA_BROKERS", "localhost:9092")},
			PushFCMKey: getEnv("FCM_KEY", ""),
			Postgres: PostgresConfig{
				Host:     getEnv("POSTGRES_HOST", "localhost"),
				Port:     getEnvAsInt("POSTGRES_PORT", 5432),
				User:     getEnv("POSTGRES_USER", "avenir"),
				Password: getEnv("DATABASE_PASSWORD", ""),
				DBName:   getEnv("POSTGRES_DBNAME", "notification_service"),
			},
			UserServiceURL: getEnv("USER_SERVICE_URL", "http://localhost:8080"),
		}
	}

	// Продакшен
	return &Config{
		Redis: redis.Options{
			Addr: "redis-master.default.svc.cluster.local:6379",
		},
		Broker:     []string{"100.64.0.2:9092"},
		PushFCMKey: os.Getenv("FCM_KEY"),
		Postgres: PostgresConfig{
			Host:     "100.64.0.2",
			Port:     5432,
			User:     "avenir",
			Password: os.Getenv("DATABASE_PASSWORD"),
			DBName:   "notification_service",
		},
		UserServiceURL: "http://avenirbackend-service.avenir.svc.cluster.local:3000",
	}
}

// Вспомогательные функции
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
