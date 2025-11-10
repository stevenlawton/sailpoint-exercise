package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/sp/job-runner/go/internal/app"
)

const (
	scriptTimeoutSeconds = 5
	maxJobs              = 10
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	ctx := context.Background()

	runner := app.NewApp(scriptTimeoutSeconds * time.Second)

	if err := runner.Run(ctx, maxJobs); err != nil {
		logger.Error("Job runner exited", "error", err)
	}
}
