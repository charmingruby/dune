package config

import "github.com/charmingruby/erebor/env"

type Config struct {
	Port        string `env:"PORT"         envDefault:"4000"`
	DatabaseURL string `env:"DATABASE_URL" envDefault:"postgres://postgres:postgres@localhost:5432/ticket?sslmode=disable"`
}

func Load() (*Config, error) {
	return env.Load[Config]()
}
