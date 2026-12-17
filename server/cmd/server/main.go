// Command server starts the VMLC waitlist API and its welcome email worker.
package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/verboheit/vmlc/server/internal/application/server"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := server.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
