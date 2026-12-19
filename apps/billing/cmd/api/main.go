package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/charmingruby/erebor/httpx"
	"github.com/charmingruby/erebor/store/postgrex"
	"github.com/jmoiron/sqlx"

	"github.com/chairmanruby/dune/pkg/o11y/logger"
	"github.com/chairmanruby/dune/pkg/o11y/metric"
	"github.com/chairmanruby/dune/pkg/o11y/tracer"

	"github.com/charmingruby/dune/apps/billing/config"
	"github.com/charmingruby/dune/apps/billing/internal/billing/http/endpoint"
	"github.com/charmingruby/dune/apps/billing/internal/billing/repository"
	"github.com/charmingruby/dune/apps/billing/internal/billing/usecase"
)

const shutdownTimeout = 30 * time.Second

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
	)
	defer stop()

	log := logger.New("billing")

	cfg, err := config.Load()
	if err != nil {
		log.Error("config: error loading config", "error", err)
		return err
	}

	traces, err := tracer.New(ctx, "billing", cfg.OTLPEndpoint)
	if err != nil {
		log.Error("tracing: initialization failed", "error", err)
		return err
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := traces.Shutdown(shutdownCtx); err != nil {
			log.Error("tracing: shutdown failed", "error", err)
		}
	}()

	metrics, err := metric.New(ctx, "billing", cfg.OTLPEndpoint)
	if err != nil {
		log.Error("metrics: initialization failed", "error", err)
		return err
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := metrics.Shutdown(shutdownCtx); err != nil {
			log.Error("metrics: shutdown failed", "error", err)
		}
	}()

	log.Info("postgres: connecting...")
	db, err := postgrex.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("postgres: connection error", "error", err)
		return err
	}
	log.Info("postgres: connected")

	chargeRepo, err := repository.NewChargeRepository(db)
	if err != nil {
		log.Error("billing: repository initialization failed", "error", err)
		return err
	}
	srv, router := httpx.NewServer(cfg.Port)
	if cfg.OTLPEndpoint != "" {
		srv.Handler = tracer.HTTPHandler(srv.Handler, "billing")
	}
	endpoint.New(router, usecase.New(chargeRepo))

	shutdownErrCh := make(chan error, 1)
	go shutdown(ctx, log, shutdownErrCh, srv, db)

	log.Info("server: running...", "port", cfg.Port)
	if err := srv.Start(); err != nil {
		log.Error("server: start error", "error", err)

		stop()
		<-shutdownErrCh
		return err
	}

	if err := <-shutdownErrCh; err != nil {
		log.Error("shutdown: shutdown error", "error", err)
		return err
	}

	log.Info("shutdown: gracefully shutdown")
	return nil
}

func shutdown(
	ctx context.Context,
	log *slog.Logger,
	errCh chan error,
	srv *httpx.Server,
	db *sqlx.DB,
) {
	<-ctx.Done()
	log.Info("shutdown: signal received, starting graceful shutdown...")

	ctxTimeout, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	var err error

	if closeErr := srv.Close(ctxTimeout); closeErr != nil {
		if errors.Is(closeErr, context.DeadlineExceeded) {
			closeErr = errors.New("http server: deadline exceeded, forcing shutdown")
		}

		err = errors.Join(err, closeErr)
	}

	if closeErr := db.Close(); closeErr != nil {
		err = errors.Join(err, closeErr)
	}

	errCh <- err
}
