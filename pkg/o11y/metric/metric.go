// Package metric configures Dune's optional OTLP HTTP metrics.
package metric

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"

	"github.com/chairmanruby/dune/pkg/o11y"
)

// Meter owns the process's metric provider.
type Meter struct {
	provider *sdkmetric.MeterProvider
}

// New configures metrics when endpoint is set to an OTLP HTTP base URL.
func New(ctx context.Context, service, endpoint string) (*Meter, error) {
	if endpoint == "" {
		return &Meter{}, nil
	}
	url, err := o11y.Endpoint(endpoint, "metrics")
	if err != nil {
		return nil, err
	}
	exporter, err := otlpmetrichttp.New(ctx, otlpmetrichttp.WithEndpointURL(url))
	if err != nil {
		return nil, err
	}
	provider := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exporter)),
		sdkmetric.WithResource(resource.NewSchemaless(attribute.String("service.name", service))),
	)
	otel.SetMeterProvider(provider)
	return &Meter{provider: provider}, nil
}

// Shutdown flushes pending measurements.
func (m *Meter) Shutdown(ctx context.Context) error {
	if m.provider == nil {
		return nil
	}
	return m.provider.Shutdown(ctx)
}
