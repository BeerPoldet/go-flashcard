package usersessionupdate

import (
	"context"
	"fmt"

	sqlc "github.com/beerpoldet/flash-card-go/gen/sqlc/usersessionupdate"
	"github.com/beerpoldet/flash-card-go/internal/adapters/pgxutil"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgres struct {
	pool  *pgxpool.Pool
	query *sqlc.Queries
}

func newPostgres(pool *pgxpool.Pool) *postgres {
	return &postgres{
		pool:  pool,
		query: sqlc.New(pool),
	}
}

func (p *postgres) withTrx(ctx context.Context, cb func(db db) error) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := cb(&postgres{pool: p.pool, query: p.query.WithTx(tx)}); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func (p *postgres) updateFirebaseCloudMessagingByID(
	ctx context.Context,
	sessionID string,
	firebaseCloudMessagingToken string,
) (int64, error) {
	sessionIDUUID, err := pgxutil.PgUUID(sessionID)
	if err != nil {
		return 0, fmt.Errorf("create sessionIDUUID: %w", err)
	}
	count, err := p.query.UpdateFirebaseCloudMessagingByID(
		ctx,
		sqlc.UpdateFirebaseCloudMessagingByIDParams{
			FirebaseCloudMessagingToken: pgxutil.PgText(firebaseCloudMessagingToken),
			ID:                          sessionIDUUID,
		},
	)
	if err != nil {
		return 0, fmt.Errorf("postgres UpdateFirebaseCloudMessagingByID: %w", err)
	}
	return count, nil
}

func (p *postgres) clearExistingFirebaseCloudMessagingToken(
	ctx context.Context,
	sessionID string,
	firebaseCloudMessagingToken string,
) error {
	sessionIDUUID, err := pgxutil.PgUUID(sessionID)
	if err != nil {
		return fmt.Errorf("create sessionIDUUID: %w", err)
	}
	err = p.query.ClearExistingFirebaseCloudMessagingToken(
		ctx,
		sqlc.ClearExistingFirebaseCloudMessagingTokenParams{
			ID:                          sessionIDUUID,
			FirebaseCloudMessagingToken: pgxutil.PgText(firebaseCloudMessagingToken),
		},
	)
	if err != nil {
		return fmt.Errorf("postgres clearExistingFirebaseCloudMessagingToken: %w", err)
	}
	return nil
}
