-- name: InsertFlashcard :one
INSERT INTO flashcards (
  title,
  content
)
VALUES (
  @title,
  @content
)
RETURNING id, created_at;
