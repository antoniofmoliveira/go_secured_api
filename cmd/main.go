package main

import (
	"context"
	"log/slog"
	"os"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	server := createServer()

	err := runServer(ctx, server, 3*time.Second)
	if err != nil {
		slog.Error("Server error", "Error", err)
		os.Exit(1)
	}
}
