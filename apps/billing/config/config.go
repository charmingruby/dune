package config

import "github.com/charmingruby/erebor/env"

type Config struct {
	OTLPEndpoint string `env:"OTEL_EXPORTER_OTLP_ENDPOINT"`
	Port         string `env:"PORT"                        envDefault:"4001"`
	DatabaseURL  string `env:"DATABASE_URL"                envDefault:"postgres://postgres:postgres@localhost:5433/billing?sslmode=disable"`
}

func Load() (*Config, error) {
	return env.Load[Config]()
}
