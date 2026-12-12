package flashcardcreate

import (
	"context"
	"fmt"

	sqlcflashcardcreate "github.com/beerpoldet/flash-card-go/gen/sqlc/flashcardcreate"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgres struct {
	queries *sqlcflashcardcreate.Queries
}

func newPostgres(pool *pgxpool.Pool) *postgres {
	return &postgres{
		queries: sqlcflashcardcreate.New(pool),
	}
}

func (p *postgres) insertFlashcard(
	ctx context.Context,
	title string,
	content string,
) (insertedFlashcard, error) {
	result, err := p.queries.InsertFlashcard(ctx, sqlcflashcardcreate.InsertFlashcardParams{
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
