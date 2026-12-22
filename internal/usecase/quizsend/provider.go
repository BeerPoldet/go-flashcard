package quizsend

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewWorkerLive(
	ctx context.Context,
	pool *pgxpool.Pool,
	lgr logger,
	cfg Config,
) (*Worker, error) {
	db := newPostgres(pool)
	fm, err := newFirebaseMessaging(ctx, cfg.FirebaseServiceAccountKeyPath)
	if err != nil {
		return nil, err
	}
	uc := newService(db, lgr, fm)
	return newWorker(uc, lgr), nil
}
