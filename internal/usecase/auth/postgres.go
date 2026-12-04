package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	sqlcauth "github.com/beerpoldet/flash-card-go/gen/sqlc/auth"
	"github.com/beerpoldet/flash-card-go/internal/adapters/pgxutil"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgres struct {
	pool  *pgxpool.Pool
	query *sqlcauth.Queries
}

func newPostgres(pool *pgxpool.Pool) *postgres {
	return &postgres{
		pool:  pool,
		query: sqlcauth.New(pool),
	}
}

func (p *postgres) selectAccountByProvider(
	ctx context.Context,
	provider string,
	providerUserID string,
) (account, error) {
	result, err := p.query.SelectAccountByProvider(
		ctx,
		sqlcauth.SelectAccountByProviderParams{Provider: provider, ProviderUserID: providerUserID},
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return account{}, fmt.Errorf("select account by provider: %w", errRecordNotFound)
	}
	if err != nil {
		return account{}, fmt.Errorf("select account by provider: %w", err)
	}
	return account{
		userID:         result.AccountUserID.String(),
		provider:       result.AccountProvider,
		providerUserID: result.AccountProviderUserID,
		email:          result.AccountEmail.String,
	}, nil
}

type newUserAccount struct {
	displayName     string
	avatarURL       string
	provider        string
	providerUserID  string
	email           string
	emailVerifiedAt time.Time
}

func (p *postgres) insertUserAccount(
	ctx context.Context,
	userAccount newUserAccount,
) (account, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return account{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	trx := p.query.WithTx(tx)
	userID, err := trx.InsertUser(ctx, sqlcauth.InsertUserParams{
		DisplayName:     pgxutil.PgText(userAccount.displayName),
		AvatarUrl:       pgxutil.PgText(userAccount.avatarURL),
		Email:           pgxutil.PgText(userAccount.email),
		EmailVerifiedAt: pgxutil.PgTimestamptz(userAccount.emailVerifiedAt),
	})
	if err != nil {
		if pgError, ok := errors.AsType[*pgconn.PgError](err); ok {
			switch pgError.Code {
			case pgerrcode.UniqueViolation:
				return account{}, fmt.Errorf("insert user: %w: %w", errAccountExists, pgError)
			}
		}
		return account{}, fmt.Errorf("insert user: %w", err)
	}
	if err = trx.InsertAccount(ctx, sqlcauth.InsertAccountParams{
		UserID:         userID,
		Provider:       userAccount.provider,
		ProviderUserID: userAccount.providerUserID,
		Email:          pgxutil.PgText(userAccount.email),
	}); err != nil {
		if pgError, ok := errors.AsType[*pgconn.PgError](err); ok {
			switch pgError.Code {
			case pgerrcode.UniqueViolation:
				return account{}, fmt.Errorf("insert account: %w: %w", errAccountExists, pgError)
			}
		}
		return account{}, fmt.Errorf("insert account: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return account{}, fmt.Errorf("commit: %w", err)
	}
	return account{
		userID:         userID.String(),
		provider:       userAccount.provider,
		providerUserID: userAccount.providerUserID,
		email:          userAccount.email,
	}, nil
}

func (p *postgres) updateAccountLastLogin(
	ctx context.Context,
	provider string,
	providerUserID string,
) error {
	err := p.query.UpdateAccountLastLogin(
		ctx,
		sqlcauth.UpdateAccountLastLoginParams{
			Provider:       provider,
			ProviderUserID: providerUserID,
		},
	)
	if err != nil {
		return fmt.Errorf("update account last login: %w", err)
	}
	return nil
}
