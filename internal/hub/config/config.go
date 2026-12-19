package config

import (
	"fmt"
	"log/slog"

	"github.com/lorsanstand/gontrol/internal/utils/config"
)

type Config struct {
	Port     int `env:"HTTP_PORT" envDefault:"5467"`
	GrpcPort int `env:"GRPC_PORT" envDefault:"5468"`

	LogLevel  slog.Level `env:"LOG_LEVEL" envDefault:"WARN"`
	LogFormat string     `env:"LOG_FORMAT" envDefault:"auto"`

	DBPort     int    `env:"DB_PORT,required"`
	DBHost     string `env:"DB_HOST,required"`
	DBPassword string `env:"DB_PASS,required"`
	DBUser     string `env:"DB_USER,required"`
	DBName     string `env:"DB_NAME,required"`
	DBModeSSL  string `env:"DB_SSL_MODE" envDefault:"disable"`

	HashMemory      uint32 `env:"HASH_MEMORY" envDefault:"19456"`
	HashIterations  uint32 `env:"HASH_ITERATIONS" envDefault:"2"`
	HashParallelism uint32 `env:"HASH_PARALLELISM" envDefault:"1"`
}

func Load() (*Config, error) {
	cfg := &Config{}
	if err := config.Load(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c Config) DatabaseURL() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
		c.DBModeSSL,
	)
}
