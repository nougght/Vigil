package main

import (
	"agent/internal/utils/environment"
	"context"
	"log"
	"os/signal"
	"syscall"
)

func main() {
	rootCtx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	envCheckResult, err := environment.Check(rootCtx)
	if err != nil {
		log.Fatalf("Error checking environment: %v", err)
	}

	envCheckResult.Print()

}
