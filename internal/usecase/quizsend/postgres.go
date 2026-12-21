package quizsend

import (
	"context"
	"fmt"

	sqlc "github.com/beerpoldet/flash-card-go/gen/sqlc/quizsend"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgres struct {
	query *sqlc.Queries
}

func newPostgres(pool *pgxpool.Pool) *postgres {
	return &postgres{query: sqlc.New(pool)}
}

func (p *postgres) ClaimFlashcardQuizzesToSend(
	ctx context.Context,
	limit int32,
) ([]flashcardQuiz, error) {
	results, err := p.query.ClaimFlashcardQuizzesToSend(ctx, limit)
	if err != nil {
		return []flashcardQuiz{}, fmt.Errorf("ClaimFlashcardQuizzesToSend: %w", err)
	}
	return asFlashcardQuizzes(results), nil
}

type flashcardQuiz struct {
	ID        int32
	SentCount int32
	Question  string
	UserID    string
	Title     string
}

func asFlashcardQuizzes(flashcardQuizzes []sqlc.ClaimFlashcardQuizzesToSendRow) []flashcardQuiz {
	results := make([]flashcardQuiz, 0, len(flashcardQuizzes))
	for _, f := range flashcardQuizzes {
		results = append(results, asFlashcardQuiz(&f))
	}
	return results
}

func asFlashcardQuiz(f *sqlc.ClaimFlashcardQuizzesToSendRow) flashcardQuiz {
	return flashcardQuiz{
		ID:        f.ID,
		SentCount: f.SentCount,
		Question:  f.Question,
		UserID:    f.UserID.String(),
		Title:     f.Title,
	}
}
