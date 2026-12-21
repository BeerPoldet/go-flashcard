package quizsend

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewWorkerLive(pool *pgxpool.Pool, lgr logger) *Worker {
	db := newPostgres(pool)
	fm := newFirebaseMessaging()
	uc := newService(db, lgr, fm)
	return newWorker(uc, lgr)
}
