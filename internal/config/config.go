package config

import (
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Env string `env:"ENV" envDefault:"dev"`

	HTTP struct {
		Addr         string        `env:"HTTP_ADDR" envDefault:":8080"`
		ReadTimeout  time.Duration `env:"HTTP_READ_TIMEOUT" envDefault:"5s"`
		WriteTimeout time.Duration `env:"HTTP_WRITE_TIMEOUT" envDefault:"10s"`
		IdleTimeout  time.Duration `env:"HTTP_IDLE_TIMEOUT" envDefault:"60s"`
		CORSOrigins  string        `env:"HTTP_CORS_ORIGINS" envDefault:"*"`
	}

	DB struct {
		DSN string `env:"DB_DSN" envDefault:"postgres://postgres:postgres@localhost:5432/finance?sslmode=disable"`
	}

	Auth struct {
		JWTSecret         string        `env:"JWT_SECRET" envDefault:"dev-secret-change-me"`
		TokenTTL          time.Duration `env:"JWT_TTL" envDefault:"24h"`
		BCryptCost        int           `env:"BCRYPT_COST" envDefault:"12"`
		AdminSeedEmail    string        `env:"ADMIN_SEED_EMAIL" envDefault:"admin@example.com"`
		AdminSeedPassword string        `env:"ADMIN_SEED_PASSWORD" envDefault:""`
	}

	Worker struct {
		Interval time.Duration `env:"WORKER_INTERVAL" envDefault:"1m"`
	}

	Logging struct {
		FilePath string `env:"LOG_FILE" envDefault:"./logs/app.json"`
		Level    string `env:"LOG_LEVEL" envDefault:"info"`
	}
}

func Load() (Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
