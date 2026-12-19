package config

import "github.com/charmingruby/erebor/env"

type Config struct {
	OTLPEndpoint string `env:"OTEL_EXPORTER_OTLP_ENDPOINT"`
	CustomerURL  string `env:"CUSTOMER_URL"                envDefault:"http://localhost:4002"`
	Port         string `env:"PORT"                        envDefault:"4003"`
	DatabaseURL  string `env:"DATABASE_URL"                envDefault:"postgres://postgres:postgres@localhost:5435/notification?sslmode=disable"`
}

func Load() (*Config, error) {
	return env.Load[Config]()
}
