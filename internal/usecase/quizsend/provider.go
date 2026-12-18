package quizsend

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewWorkerLive(pool *pgxpool.Pool, lgr logger) *Worker {
	db := newPostgres(pool)
	uc := newService(db, lgr)
	return newWorker(uc, lgr)
}
