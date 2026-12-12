package flashcardlist

import (
	"context"
	"fmt"
	"time"

	sqlcflashcardlist "github.com/beerpoldet/flash-card-go/gen/sqlc/flashcardlist"
	pgxutil "github.com/beerpoldet/flash-card-go/internal/adapters/pgxutil"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgres struct {
	queries *sqlcflashcardlist.Queries
}

func newPostgres(pool *pgxpool.Pool) *postgres {
	return &postgres{queries: sqlcflashcardlist.New(pool)}
}

func (p *postgres) ListFlashcardsByCreatedAtAsc(
	ctx context.Context,
	limit int32,
) ([]flashcard, error) {
	flashcards, err := p.queries.FlashcardListByCreatedAtAsc(ctx, limit)
	if err != nil {
		return []flashcard{}, fmt.Errorf("ListFlashcards: %w", err)
	}
	return asFlashcards(flashcards), nil
}

func (p *postgres) ListFlashcardsByCreatedAtAscAfter(
	ctx context.Context,
	createdAt time.Time,
	id int32,
	limit int32,
) ([]flashcard, error) {
	flashcards, err := p.queries.FlashcardListByCreatedAtAscAfter(
		ctx,
		sqlcflashcardlist.FlashcardListByCreatedAtAscAfterParams{
			Lim:       limit,
			CreatedAt: pgxutil.PgTimestamptz(createdAt),
			ID:        id,
		},
	)
	if err != nil {
		return []flashcard{}, fmt.Errorf("ListFlashcards: %w", err)
	}
	return asFlashcards(flashcards), nil
}

func (p *postgres) ListFlashcardsByCreatedAtDesc(
	ctx context.Context,
	limit int32,
) ([]flashcard, error) {
	flashcards, err := p.queries.FlashcardListByCreatedAtDesc(ctx, limit)
	if err != nil {
		return []flashcard{}, fmt.Errorf("ListFlashcards: %w", err)
	}
	return asFlashcards(flashcards), nil
}

func (p *postgres) ListFlashcardsByCreatedAtDescAfter(
	ctx context.Context,
	createdAt time.Time,
	id int32,
	limit int32,
) ([]flashcard, error) {
	flashcards, err := p.queries.FlashcardListByCreatedAtDescAfter(
		ctx,
		sqlcflashcardlist.FlashcardListByCreatedAtDescAfterParams{
			Lim:       limit,
			CreatedAt: pgxutil.PgTimestamptz(createdAt),
			ID:        id,
		},
	)
	if err != nil {
		return []flashcard{}, fmt.Errorf("ListFlashcards: %w", err)
	}
	return asFlashcards(flashcards), nil
}

func asFlashcards(flashcards []sqlcflashcardlist.Flashcard) []flashcard {
	flashcardModels := make([]flashcard, 0, len(flashcards))
	for _, f := range flashcards {
		flashcardModels = append(flashcardModels, asFlashcard(&f))
	}
	return flashcardModels
}

func asFlashcard(f *sqlcflashcardlist.Flashcard) flashcard {
	return flashcard{
		ID:        f.ID,
		Title:     f.Title,
		Content:   f.Content,
		CreatedAt: f.CreatedAt.Time,
	}
}
