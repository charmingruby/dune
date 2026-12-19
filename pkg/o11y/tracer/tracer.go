// Package tracer configures Dune's optional OTLP HTTP tracing.
package tracer

import (
	"context"
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"github.com/chairmanruby/dune/pkg/o11y"
)

// Tracer owns the process's trace provider.
type Tracer struct {
	provider *sdktrace.TracerProvider
}

// New configures tracing when endpoint is set to an OTLP HTTP base URL.
func New(ctx context.Context, service, endpoint string) (*Tracer, error) {
	if endpoint == "" {
		return &Tracer{}, nil
	}
	url, err := o11y.Endpoint(endpoint, "traces")
	if err != nil {
		return nil, err
	}
	exporter, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(url))
	if err != nil {
		return nil, err
	}
	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewSchemaless(attribute.String("service.name", service))),
	)
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	return &Tracer{provider: provider}, nil
}

// Shutdown flushes pending spans.
func (t *Tracer) Shutdown(ctx context.Context) error {
	if t.provider == nil {
		return nil
	}
	return t.provider.Shutdown(ctx)
}

// HTTPHandler instruments incoming requests using the configured providers.
func HTTPHandler(handler http.Handler, service string) http.Handler {
	return otelhttp.NewHandler(handler, service)
}

// Transport propagates trace context and instruments outgoing requests.
func Transport(base http.RoundTripper) http.RoundTripper {
	return otelhttp.NewTransport(base)
}
