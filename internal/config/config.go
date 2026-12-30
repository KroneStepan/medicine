package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	ServerPort string `envconfig:"SERVER_PORT" required:"true"`
	DBHost     string `envconfig:"POSTGRES_HOST" required:"true"`
	DBPort     string `envconfig:"POSTGRES_PORT" required:"true"`
	DBUser     string `envconfig:"POSTGRES_USER" required:"true"`
	DBPassword string `envconfig:"POSTGRES_PASSWORD" required:"true"`
	DBName     string `envconfig:"POSTGRES_DBNAME" required:"true"`
	DBSSLMode  string `envconfig:"POSTGRES_SSLMODE" required:"true"`

	NextTakingsWindow time.Duration `envconfig:"NEXT_TAKINGS_WINDOW" required:"true"`
}

func Load() (Config, error) {
	var config Config

	if err := envconfig.Process("", &config); err != nil {
		return Config{}, fmt.Errorf("process envconfig database: %w", err)
	}

	if config.NextTakingsWindow <= 0 {
		return Config{}, fmt.Errorf("NextTakingsWindow from .env <= 0")
	}

	return config, nil
}
