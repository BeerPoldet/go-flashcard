package usersessionupdate

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewHandlerLive(pool *pgxpool.Pool, lgr logger) *Handler {
	db := newPostgres(pool)
	uc := newService(db, lgr)
	return newHandler(uc, lgr)
}
