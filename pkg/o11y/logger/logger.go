// Package logger configures Dune's process logger.
package logger

import (
	"context"
	"log/slog"

	"github.com/charmingruby/erebor/o11y/logging"
	"go.opentelemetry.io/otel/trace"
)

// New configures the shared Erebor logger and includes trace IDs in request logs.
func New(service string) *slog.Logger {
	log := logging.Log
	if log == nil {
		log = logging.InitLogger()
	}
	log = slog.New(traceHandler{Handler: log.Handler()}).With("service", service)
	logging.Log = log
	slog.SetDefault(log)
	return log
}

type traceHandler struct {
	slog.Handler
}

func (h traceHandler) Handle(ctx context.Context, record slog.Record) error {
	if span := trace.SpanContextFromContext(ctx); span.IsValid() {
		record.AddAttrs(slog.String("trace_id", span.TraceID().String()), slog.String("span_id", span.SpanID().String()))
	}
	return h.Handler.Handle(ctx, record)
}

func (h traceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return traceHandler{Handler: h.Handler.WithAttrs(attrs)}
}

func (h traceHandler) WithGroup(name string) slog.Handler {
	return traceHandler{Handler: h.Handler.WithGroup(name)}
}
