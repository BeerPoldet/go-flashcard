package quizsend

import (
	"context"
	"time"

	"github.com/go-co-op/gocron/v2"
)

type usecase interface {
	sendQuizzes(ctx context.Context) error
}

type Worker struct {
	uc  usecase
	lgr logger
}

func newWorker(uc usecase, lgr logger) *Worker {
	return &Worker{
		uc:  uc,
		lgr: lgr,
	}
}

func (w *Worker) Run(ctx context.Context, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	w.lgr.Info("worker task started")
	return w.uc.sendQuizzes(ctx)
}

func (w *Worker) Schedule(
	ctx context.Context,
	s gocron.Scheduler,
	cronExpression string,
	timeout time.Duration,
) (gocron.Job, error) {
	w.lgr.Info("schedule with", "cron expression", cronExpression)
	return s.NewJob(
		gocron.CronJob(
			cronExpression,
			false,
		),
		gocron.NewTask(func() error {
			return w.Run(ctx, timeout)
		}),
		gocron.WithName("quiz-send"),
	)
}
