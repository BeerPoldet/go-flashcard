package quizsend

import (
	"context"
	"fmt"
	"math/rand/v2"
)

type db interface {
	ClaimFlashcardQuizzesToSend(
		ctx context.Context,
		limit int32,
	) ([]flashcardQuiz, error)
}

type pushMessage struct {
	token string
	title string
	body  string
}

type pushResult struct {
	token string
	err   error
}

type pusher interface {
	pushNotifications(
		ctx context.Context,
		messages []pushMessage,
	) ([]pushResult, error)
}

type service struct {
	db     db
	lgr    logger
	pusher pusher
}

type Config struct {
	FirebaseServiceAccountKeyPath string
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
	if err != nil {
		return err
	}
	if len(quizzes) == 0 {
		return nil
	}
	msgs := make([]pushMessage, 0, len(quizzes))
	for _, quiz := range quizzes {
		msgs = append(msgs, pushMessage{
			token: quiz.UserID,
			title: titles[rand.IntN(len(titles))],
			body:  quiz.Title,
		})
	}
	pushResults, err := s.pusher.pushNotifications(ctx, msgs)
	if err != nil {
		s.lgr.Error("push notifications", "error", err)
		return fmt.Errorf("push notifications: %w", err)
	}
	for i, res := range pushResults {
		if res.err != nil {
			s.lgr.Info(
				"push notifications response",
				"quizID",
				quizzes[i].ID,
				"error",
				res.err,
			)
			// TODO: de-register token
		}
	}

	return nil
}

var titles = []string{
	"See if you learned and remembered this?",
	"To make it sink, here is your challenge",
	"Quiz to test your learning is ready",
}
