package quizsend

import (
	"context"

	"github.com/davecgh/go-spew/spew"
)

type db interface {
	ClaimFlashcardQuizzesToSend(
		ctx context.Context,
		limit int32,
	) ([]flashcardQuiz, error)
}

type pusher interface {
	pushNotification()
}

type service struct {
	db     db
	lgr    logger
	pusher pusher
}

func newService(db db, lgr logger, pusher pusher) *service {
	return &service{
		db:     db,
		lgr:    lgr,
		pusher: pusher,
	}
}

func (s *service) sendQuizzes(ctx context.Context) error {
	s.lgr.Info("start sending quizzes")
	quizzes, err := s.db.ClaimFlashcardQuizzesToSend(ctx, 3)
	spew.Dump("quizzes DueFlashcardQuizzes:", quizzes)
	if err != nil {
		return err
	}
	for range quizzes {
		s.pusher.pushNotification()
	}

	return nil
}
