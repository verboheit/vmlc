package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"
)

type listenerServer struct {
	*http.Server
	listener net.Listener
}

func (s listenerServer) ListenAndServe() error { return s.Serve(s.listener) }

type failingServer struct{ err error }

func (s failingServer) ListenAndServe() error          { return s.err }
func (s failingServer) Shutdown(context.Context) error { return nil }
func (s failingServer) Close() error                   { return nil }

func TestStartupErrorStopsWorker(t *testing.T) {
	want := errors.New("listen failed")
	stopped := make(chan struct{})
	err := runLifecycle(context.Background(), failingServer{want}, func(ctx context.Context) {
		<-ctx.Done()
		close(stopped)
	}, time.Second)
	if !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
	select {
	case <-stopped:
	default:
		t.Fatal("worker not stopped before return")
	}
}

func TestCanceledBeforeStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	started := false
	err := runLifecycle(ctx, failingServer{errors.New("unexpected start")}, func(context.Context) { started = true }, time.Second)
	if err != nil || started {
		t.Fatalf("err = %v, worker started = %v", err, started)
	}
}

func TestCancellationDrainsRequestsBeforeStoppingWorker(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	entered := make(chan struct{})
	release := make(chan struct{})
	workerStopped := make(chan struct{})
	srv := listenerServer{Server: &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		<-release
		w.WriteHeader(http.StatusNoContent)
	})}, listener: listener}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		result <- runLifecycle(ctx, srv, func(ctx context.Context) { <-ctx.Done(); close(workerStopped) }, 2*time.Second)
	}()
	response := make(chan error, 1)
	go func() {
		resp, err := http.Get("http://" + listener.Addr().String())
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode != http.StatusNoContent {
				err = errors.New("unexpected status")
			}
		}
		response <- err
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("request did not start")
	}
	cancel()
	select {
	case <-workerStopped:
		t.Fatal("worker stopped before request drained")
	case <-result:
		t.Fatal("lifecycle returned before request drained")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	if err := <-response; err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("shutdown timed out")
	}
	select {
	case <-workerStopped:
	default:
		t.Fatal("worker not stopped before return")
	}
}
