package flashcardcreate

import (
	"context"
	"fmt"
	"time"
)

type db interface {
	insertFlashcard(
		ctx context.Context,
		title string,
		content string,
	) (insertedFlashcard, error)
}

type insertedFlashcard struct {
	ID        int32
	CreatedAt time.Time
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
	input createFlashcardInput,
) (insertedFlashcard, error) {
	result, err := s.db.insertFlashcard(ctx, input.title, input.content)
	if err != nil {
		return insertedFlashcard{}, fmt.Errorf("service insert flashcard: %w", err)
	}
	return result, nil
}

type createFlashcardInput struct {
	title   string
	content string
}
