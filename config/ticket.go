package config

import "github.com/charmingruby/erebor/env"

type TicketConfig struct {
	OTLPEndpoint    string `env:"OTEL_EXPORTER_OTLP_ENDPOINT"`
	BillingURL      string `env:"BILLING_URL"                 envDefault:"http://localhost:4001"`
	NotificationURL string `env:"NOTIFICATION_URL"            envDefault:"http://localhost:4003"`
	BillingToken    string `env:"BILLING_TOKEN"`
	Port            string `env:"PORT"                        envDefault:"4000"`
	DatabaseURL     string `env:"DATABASE_URL"                envDefault:"postgres://postgres:postgres@localhost:5432/ticket?sslmode=disable"`
}

func LoadTicketConfig() (*TicketConfig, error) {
	return env.Load[TicketConfig]()
}
