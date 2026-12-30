package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/infrastructure/config"
	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/infrastructure/logging"
	"mingli.local/platform/internal/modules/tasks"
)

func main() {
	if err := run(); err != nil {
		slog.Error("worker terminated", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	logger := logging.New(cfg.Environment)
	slog.SetDefault(logger)
	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := database.Open(rootCtx, cfg.DBDriver, cfg.DBDSN)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	logger.Info("worker started", "worker_id", cfg.WorkerID, "poll", cfg.WorkerPoll, "database", cfg.DBDriver)
	for {
		if rootCtx.Err() != nil {
			logger.Info("worker stopped")
			return nil
		}
		now := time.Now().UTC()
		if recovered, err := tasks.RecoverExpired(rootCtx, db, now, cfg.TaskLeaseTimeout); err != nil {
			if rootCtx.Err() != nil {
				return nil
			}
			logger.Error("recover expired tasks", "error", err)
		} else if recovered > 0 {
			logger.Warn("recovered expired tasks", "count", recovered)
		}
		task, err := tasks.Claim(rootCtx, db, cfg.DBDriver, cfg.WorkerID, time.Now().UTC())
		if err != nil {
			if rootCtx.Err() != nil {
				return nil
			}
			logger.Error("claim task", "error", err)
			if !sleep(rootCtx, cfg.WorkerPoll) {
				return nil
			}
			continue
		}
		if task == nil {
			if !sleep(rootCtx, cfg.WorkerPoll) {
				logger.Info("worker stopped")
				return nil
			}
			continue
		}
		execute(rootCtx, db, cfg, logger, *task)
	}
}

func execute(ctx context.Context, db *sqlx.DB, cfg config.Config, logger *slog.Logger, task tasks.Task) {
	timeout := time.Duration(task.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	taskCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	result, err := handle(taskCtx, task)
	markCtx, markCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer markCancel()
	if err != nil {
		logger.Warn("task failed", "task_id", task.ID, "type", task.Type, "attempt", task.Attempts, "error", err)
		if markErr := tasks.Fail(markCtx, db, task, cfg.WorkerID, err, time.Now().UTC()); markErr != nil && !errors.Is(markErr, tasks.ErrTaskLeaseLost) {
			logger.Error("record task failure", "task_id", task.ID, "error", markErr)
		}
		return
	}
	if err := tasks.Complete(markCtx, db, task, cfg.WorkerID, result); err != nil {
		if !errors.Is(err, tasks.ErrTaskLeaseLost) {
			logger.Error("complete task", "task_id", task.ID, "error", err)
		}
		return
	}
	logger.Info("task succeeded", "task_id", task.ID, "type", task.Type, "attempt", task.Attempts)
}

func handle(ctx context.Context, task tasks.Task) (any, error) {
	switch task.Type {
	case "system.echo":
		var payload struct {
			Message string `json:"message"`
		}
		if err := json.Unmarshal([]byte(task.PayloadJSON), &payload); err != nil {
			return nil, fmt.Errorf("decode echo payload: %w", err)
		}
		if payload.Message == "" || utf8.RuneCountInString(payload.Message) > 500 {
			return nil, fmt.Errorf("invalid echo message")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		return map[string]any{"message": payload.Message, "verified": true}, nil
	default:
		return nil, fmt.Errorf("unsupported task type %q", task.Type)
	}
}

func sleep(ctx context.Context, duration time.Duration) bool {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
