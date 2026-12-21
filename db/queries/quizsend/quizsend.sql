-- name: ClaimFlashcardQuizzesToSend :many
UPDATE flashcard_quizzes q
SET
  last_sent_at = NOW(),
  sent_count = q.sent_count + 1
FROM flashcards f
WHERE q.flashcard_id = f.id
  AND q.id IN (
    SELECT id FROM flashcard_quizzes
    WHERE
      last_sent_at IS NULL
      AND (
        sent_count = 0
        OR (
          sent_count = 1
          AND last_sent_at <= NOW() - interval '5 days'
        )
      )
      AND answered_at IS NULL
      AND answer_quality IS NULL
      AND due_at <= NOW()
    ORDER BY due_at ASC, id ASC
    LIMIT @lim
    FOR UPDATE SKIP LOCKED
  )
RETURNING q.id, q.sent_count, q.question, f.user_id, f.title;
