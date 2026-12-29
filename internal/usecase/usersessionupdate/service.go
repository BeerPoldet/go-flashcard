package usersessionupdate

import (
	"context"
	"errors"
	"fmt"
)

type db interface {
	withTrx(ctx context.Context, cb func(db db) error) error
	updateFirebaseCloudMessagingByID(
		ctx context.Context,
		sessionID string,
		firebaseCloudMessagingToken string,
	) (int64, error)
	clearExistingFirebaseCloudMessagingToken(
		ctx context.Context,
		sessionID string,
		firebaseCloudMessagingToken string,
	) error
}

type service struct {
	db  db
	lgr logger
}

func newService(db db, lgr logger) *service {
	return &service{
		db:  db,
		lgr: lgr,
	}
}

func (s *service) Perform(
	ctx context.Context,
	input userSessionUpdateInput,
) error {
	err := s.db.withTrx(ctx, func(trx db) error {
		err := trx.clearExistingFirebaseCloudMessagingToken(
			ctx,
			input.sessionID,
			input.firebaseCloudMessagingToken,
		)
		if err != nil {
			return fmt.Errorf("clearExistingFirebaseCloudMessagingToken: %w", err)
		}
		count, err := trx.updateFirebaseCloudMessagingByID(
			ctx,
			input.sessionID,
			input.firebaseCloudMessagingToken,
		)
		if err != nil {
			return fmt.Errorf("updateFirebaseCloudMessagingByID: %w", err)
		}
		if count == 0 {
			return errSessionRevoked
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("with transaction: %w", err)
	}

	return nil
}

type userSessionUpdateInput struct {
	firebaseCloudMessagingToken string
	sessionID                   string
}

var errSessionRevoked = errors.New("user session revoked")
