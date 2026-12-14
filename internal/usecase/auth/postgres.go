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

type newUser struct {
	displayName     string
	avatarURL       string
	email           string
	emailVerifiedAt time.Time
}

type newAccount struct {
	userID         string
	provider       string
	providerUserID string
	email          string
}

func (p *postgres) insertUser(
	ctx context.Context,
	user newUser,
) (string, error) {
	userID, err := p.query.InsertUser(ctx, sqlcauth.InsertUserParams{
		DisplayName:     pgxutil.PgText(user.displayName),
		AvatarUrl:       pgxutil.PgText(user.avatarURL),
		Email:           pgxutil.PgText(user.email),
		EmailVerifiedAt: pgxutil.PgTimestamptz(user.emailVerifiedAt),
	})
	if err != nil {
		if pgError, ok := errors.AsType[*pgconn.PgError](err); ok {
			switch pgError.Code {
			case pgerrcode.UniqueViolation:
				return "", fmt.Errorf("insert user: %w: %w", errRecordExists, pgError)
			}
		}
		return "", fmt.Errorf("insert user: %w", err)
	}
	return userID.String(), nil
}

func (p *postgres) insertAccount(
	ctx context.Context,
	acc newAccount,
) (account, error) {
	userIDUUID, err := pgxutil.PgUUID(acc.userID)
	if err != nil {
		return account{}, fmt.Errorf("parse user id: %w", err)
	}
	if err := p.query.InsertAccount(ctx, sqlcauth.InsertAccountParams{
		UserID:         userIDUUID,
		Provider:       acc.provider,
		ProviderUserID: acc.providerUserID,
		Email:          pgxutil.PgText(acc.email),
	}); err != nil {
		if pgError, ok := errors.AsType[*pgconn.PgError](err); ok {
			switch pgError.Code {
			case pgerrcode.UniqueViolation:
				return account{}, fmt.Errorf("insert account: %w: %w", errRecordExists, pgError)
			}
		}
		return account{}, fmt.Errorf("insert account: %w", err)
	}
	return account(acc), nil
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

func (p *postgres) selectRefreshTokenForUpdate(
	ctx context.Context,
	jti string,
	userID string,
) error {
	userIDUUID, err := pgxutil.PgUUID(userID)
	if err != nil {
		return fmt.Errorf("parse user id: %w", err)
	}
	_, err = p.query.SelectRefreshTokenForUpdate(
		ctx,
		sqlcauth.SelectRefreshTokenForUpdateParams{
			UserID: userIDUUID,
			Jti:    jti,
		},
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("select refresh token: %w", errRecordNotFound)
	}
	if err != nil {
		return fmt.Errorf("select refresh token: %w", err)
	}
	return nil
}

func (p *postgres) insertRefreshToken(
	ctx context.Context,
	jti string,
	userID string,
	expiresAt time.Time,
) error {
	userIDUUID, err := pgxutil.PgUUID(userID)
	if err != nil {
		return fmt.Errorf("parse user id: %w", err)
	}
	_, err = p.query.InsertRefreshToken(ctx, sqlcauth.InsertRefreshTokenParams{
		UserID:    userIDUUID,
		Jti:       jti,
		ExpiresAt: pgxutil.PgTimestamptz(expiresAt),
	})
	if err != nil {
		if pgError, ok := errors.AsType[*pgconn.PgError](err); ok {
			switch pgError.Code {
			case pgerrcode.UniqueViolation:
				return fmt.Errorf("insert refresh token: %w: %w", errRecordExists, pgError)
			}
		}
		return fmt.Errorf("insert refresh token: %w", err)
	}
	return nil
}

func (p *postgres) updateRefreshTokenUsedAt(
	ctx context.Context,
	jti string,
	userID string,
) error {
	userIDUUID, err := pgxutil.PgUUID(userID)
	if err != nil {
		return fmt.Errorf("parse user id: %w", err)
	}
	_, err = p.query.UpdateRefreshTokenUsedAt(ctx, sqlcauth.UpdateRefreshTokenUsedAtParams{
		UserID: userIDUUID,
		Jti:    jti,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("update refresh token used at no rows: %w", errRecordNotFound)
	}
	if err != nil {
		return fmt.Errorf("update refresh token used at: %w", err)
	}
	return nil
}
