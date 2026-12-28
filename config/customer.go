package config

import "github.com/charmingruby/erebor/env"

type CustomerConfig struct {
	OTLPEndpoint string `env:"OTEL_EXPORTER_OTLP_ENDPOINT"`
	Port         string `env:"PORT"                        envDefault:"4002"`
	DatabaseURL  string `env:"DATABASE_URL"                envDefault:"postgres://postgres:postgres@localhost:5434/customer?sslmode=disable"`
}

func LoadCustomerConfig() (*CustomerConfig, error) {
	return env.Load[CustomerConfig]()
}
