package quizsend

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgres struct{}

func newPostgres(pool *pgxpool.Pool) *postgres {
	return &postgres{}
}
