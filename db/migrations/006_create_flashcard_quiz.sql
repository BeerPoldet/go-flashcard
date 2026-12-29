-- +goose Up
CREATE TABLE IF NOT EXISTS flashcard_quizzes (
  id SERIAL PRIMARY KEY,
  flashcard_id INTEGER NOT NULL REFERENCES flashcards(id) ON DELETE CASCADE,
  question TEXT NOT NULL,
  answer TEXT NOT NULL,
  due_at TIMESTAMPTZ NOT NULL,
  last_sent_at TIMESTAMPTZ,
  sent_count INTEGER NOT NULL DEFAULT 0,
  ease NUMERIC(4,2) NOT NULL DEFAULT 2.5,
  repetitions INTEGER NOT NULL DEFAULT 0,
  answered_at TIMESTAMPTZ,
  answer_quality SMALLINT CHECK (answer_quality IN (1,3,4,5)),
  interval_days INTEGER NOT NULL,
  created_at TIMESTAMPTZ NOT NULL default NOW(),
  CONSTRAINT flashcard_quizzes_answered_consistent
    CHECK ((answered_at IS NULL) = (answer_quality IS NULL))
);
CREATE INDEX flashcard_quizzes_due_at_idx
  ON flashcard_quizzes (due_at) WHERE answered_at IS NULL;
CREATE UNIQUE INDEX flashcard_quizzes_one_pending
  ON flashcard_quizzes (flashcard_id) WHERE answered_at IS NULL;
CREATE INDEX flashcard_quizzes_flashcard_id_idx
  ON flashcard_quizzes (flashcard_id);

-- +goose Down
DROP TABLE flashcard_quizzes;
