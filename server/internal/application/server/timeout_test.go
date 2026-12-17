package server

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

type timeoutServer struct {
	started chan struct{}
	closed  chan struct{}
}

func (s *timeoutServer) ListenAndServe() error {
	close(s.started)
	<-s.closed
	return http.ErrServerClosed
}
func (s *timeoutServer) Shutdown(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}
func (s *timeoutServer) Close() error { close(s.closed); return nil }

func TestShutdownTimeoutForcesCloseAndWaitsForWorker(t *testing.T) {
	srv := &timeoutServer{started: make(chan struct{}), closed: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	workerStopped := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		result <- runLifecycle(ctx, srv, func(ctx context.Context) {
			<-ctx.Done()
			close(workerStopped)
		}, 20*time.Millisecond)
	}()
	<-srv.started
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got %v, want deadline exceeded", err)
		}
	case <-time.After(time.Second):
		t.Fatal("shutdown did not finish")
	}
	select {
	case <-srv.closed:
	default:
		t.Fatal("HTTP server not closed")
	}
	select {
	case <-workerStopped:
	default:
		t.Fatal("worker not stopped")
	}
}
