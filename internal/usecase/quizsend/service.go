package quizsend

import "context"

type db interface{}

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

func (s *service) sendQuizzes(ctx context.Context) error {
	s.lgr.Info("start sending quizzes")
	return nil
}
