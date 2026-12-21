package flashcardcreate

import (
	"context"
	"fmt"

	sqlc "github.com/beerpoldet/flash-card-go/gen/sqlc/flashcardcreate"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgres struct {
	query *sqlc.Queries
}

func newPostgres(pool *pgxpool.Pool) *postgres {
	return &postgres{
		query: sqlc.New(pool),
	}
}

func (p *postgres) insertFlashcard(
	ctx context.Context,
	title string,
	content string,
) (insertedFlashcard, error) {
	result, err := p.query.InsertFlashcard(ctx, sqlc.InsertFlashcardParams{
		Title:   title,
		Content: content,
	})
	if err != nil {
		return insertedFlashcard{}, fmt.Errorf("postgres insert flashcard: %w", err)
	}
	return insertedFlashcard{
		ID:        result.ID,
		CreatedAt: result.CreatedAt.Time,
	}, nil
}
