package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/beerpoldet/flash-card-go/internal/adapters/logger"
	"github.com/beerpoldet/flash-card-go/internal/usecase/quizsend"
	"github.com/go-co-op/gocron/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	lgr := logger.NewLogger()
	if err := run(lgr); err != nil {
		lgr.Error("worker exited", "error", err)
		os.Exit(1)
	}
}

func run(lgr *slog.Logger) error {
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("loadConfig: %w", err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DB.ConnectionURI)
	if err != nil {
		return fmt.Errorf("create pgxpool: %w", err)
	}
	defer pool.Close()

	var w worker
	switch cfg.Job.Name {
	case "quizsend":
		w, err = quizsend.NewWorkerLive(
			ctx,
			pool,
			lgr,
			quizsend.Config{FirebaseServiceAccountKeyPath: cfg.Firebase.ServiceAccountKeyPath},
		)
		if err != nil {
			return fmt.Errorf("init new worker live: %w", err)
		}
	default:
		return fmt.Errorf(
			"specified worker doesn't match available workers: job name %q",
			cfg.Job.Name,
		)
	}
	if cfg.Job.CronExpression == "" {
		if err = w.Run(ctx, cfg.Job.Timeout); err != nil {
			return fmt.Errorf("run: %w", err)
		}
		lgr.Info("worker finished the job")
		return nil
	}

	s, err := gocron.NewScheduler(
		gocron.WithLocation(time.UTC),
		gocron.WithGlobalJobOptions(
			gocron.WithSingletonMode(gocron.LimitModeReschedule),
			gocron.WithEventListeners(
				gocron.AfterJobRunsWithError(func(
					jobID uuid.UUID,
					jobName string,
					err error,
				) {
					lgr.Error("job run", "jobName", jobName, "error", err)
				}),
			),
		),
	)
	if err != nil {
		return fmt.Errorf("new cron scheduler: %w", err)
	}

	_, err = w.Schedule(
		ctx,
		s,
		cfg.Job.CronExpression,
		cfg.Job.Timeout,
	)
	if err != nil {
		return fmt.Errorf("schedule %q: %w", cfg.Job.Name, err)
	}

	s.Start()
	lgr.Info("worker is scheduled")

	<-ctx.Done()
	if err := s.Shutdown(); err != nil {
		return fmt.Errorf("scheduler shutdown: %w", err)
	}
	return nil
}

type worker interface {
	Run(ctx context.Context, timeout time.Duration) error
	Schedule(
		ctx context.Context,
		s gocron.Scheduler,
		cronExpression string,
		timeout time.Duration,
	) (gocron.Job, error)
}
