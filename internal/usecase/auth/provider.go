package auth

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewHandlerLive(
	ctx context.Context,
	conf Config,
	pool *pgxpool.Pool,
	logger logger,
	timer timer,
) (*Handler, error) {
	provider, err := newOIDCProviderLive(ctx)
	if err != nil {
		return nil, fmt.Errorf("oidc provider: %w", err)
	}
	crypto := newCryptoRand()
	db := newPostgres(pool)
	uc := newService(conf, crypto, db, logger, provider, timer)
	return newHandler(uc, logger), nil
}
