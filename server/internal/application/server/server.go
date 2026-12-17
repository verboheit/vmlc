// Package server wires configuration, adapters, and use cases into the running
// HTTP server and its optional welcome email worker.
package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"

	"time"

	"github.com/verboheit/vmlc/server/config"
	"github.com/verboheit/vmlc/server/internal/adapters/postgres"
	"github.com/verboheit/vmlc/server/internal/adapters/resend"
	"github.com/verboheit/vmlc/server/internal/adapters/restapi"
	api "github.com/verboheit/vmlc/server/internal/application/core/api/waitlist"
	"github.com/verboheit/vmlc/server/internal/ports"
)

// Run configures and starts the HTTP server and optional welcome email worker.
func Run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := postgres.NewAdapter(ctx, cfg.Database.URL)
	if err != nil {
		return err
	}
	defer db.Close()
	var database ports.Database = db
	var worker func(context.Context)
	if cfg.Email.ResendAPIKey != "" || cfg.Email.WaitlistFrom != "" {
		sender, err := resend.NewClient(
			resend.Config{APIKey: cfg.Email.ResendAPIKey, From: cfg.Email.WaitlistFrom},
			nil,
		)
		if err != nil {
			return err
		}
		worker = (api.Worker{DB: database.Waitlist(), EmailSender: sender}).Run
	}
	limiter, err := restapi.NewWaitlistRateLimiter(restapi.RateLimitPolicy{
		Limit:      cfg.RateLimit.Waitlist.Cap,
		Window:     cfg.RateLimit.Waitlist.Window,
		MaxClients: cfg.RateLimit.Waitlist.MaxClients,
	})
	if err != nil {
		return err
	}
	api := restapi.New(restapi.Dependencies{
		UseCases:       restapi.UseCases{Waitlist: api.Waitlist{DB: database.Waitlist()}},
		TrustedOrigins: cfg.HTTP.CORS.TrustedOrigins,
		RateLimiters:   []restapi.HTTPMiddleware{limiter}},
	)
	srv := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Listening on %s", srv.Addr)
	return runLifecycle(ctx, srv, worker, 15*time.Second)
}

type httpServer interface {
	ListenAndServe() error
	Shutdown(context.Context) error
	Close() error
}

// runLifecycle keeps the worker alive until HTTP requests have drained.
func runLifecycle(ctx context.Context, srv httpServer, worker func(context.Context), timeout time.Duration) error {
	if ctx.Err() != nil {
		return nil
	}
	workerCtx, cancelWorker := context.WithCancel(context.Background())
	defer cancelWorker()
	if worker != nil {
		done := make(chan struct{})
		go func() {
			defer close(done)
			worker(workerCtx)
		}()
		defer func() { cancelWorker(); <-done }()
	}

	served := make(chan error, 1)
	go func() { served <- srv.ListenAndServe() }()
	select {
	case err := <-served:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
		return nil
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		err := srv.Shutdown(shutdownCtx)
		if err != nil {
			closeErr := srv.Close()
			<-served
			return errors.Join(fmt.Errorf("shutdown HTTP: %w", err), closeErr)
		}
		serveErr := <-served
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", serveErr)
		}
		return nil
	}
}
