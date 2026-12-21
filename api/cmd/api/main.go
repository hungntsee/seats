// Command api serves the Seats HTTP API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hungntsee/seats/api/internal/clock"
	"github.com/hungntsee/seats/api/internal/config"
	"github.com/hungntsee/seats/api/internal/email"
	"github.com/hungntsee/seats/api/internal/httpapi"
	"github.com/hungntsee/seats/api/internal/otp"
	"github.com/hungntsee/seats/api/internal/seats"
	"github.com/hungntsee/seats/api/internal/seed"
	"github.com/hungntsee/seats/api/internal/store"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	if err := run(log); err != nil {
		log.Error("startup failed", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	// On a first `docker compose up` the database may still be initialising, and
	// a hosted one may be waking from idle. Wait rather than crash-loop.
	if err := store.WaitReady(ctx, pool, 60*time.Second, log); err != nil {
		return err
	}
	if cfg.RunMigrate {
		if err := store.Migrate(ctx, pool, log); err != nil {
			return err
		}
	}

	systemClock := clock.System{}
	if cfg.Seed {
		if err := seed.Run(ctx, pool, systemClock.Now(), log); err != nil {
			return err
		}
	}

	// With no SMTP_HOST there is nothing to dial, so the mails go to the log.
	// The local demo runs that way: the code is on screen, not in an inbox.
	var sender email.Sender = email.NewLogSender(log)
	if cfg.SMTP.Host != "" {
		sender = email.NewSMTPSender(cfg.SMTP, log)
	}
	otpService := otp.NewService(cfg.OTPSecret, cfg.OTPTTL, cfg.MaxAttempts, cfg.ResendEvery)
	service := seats.NewService(pool, otpService, sender, systemClock, cfg.HoldTTL, cfg.DemoShowCodes, log)
	server := httpapi.NewServer(service, pool, systemClock, cfg, log)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("api listening",
			"port", cfg.Port,
			"smtp", cfg.SMTP.String(),
			"demoShowCodes", cfg.DemoShowCodes,
			"holdTTL", cfg.HoldTTL.String(),
			"rateLimit", cfg.RateLimit,
			"rateWindow", cfg.RateWindow.String())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
