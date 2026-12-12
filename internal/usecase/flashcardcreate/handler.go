package flashcardcreate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/beerpoldet/flash-card-go/internal/adapters/httpserver"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

type usecase interface {
	Perform(
		ctx context.Context,
		input createFlashcardInput,
	) (insertedFlashcard, error)
}

type Handler struct {
	uc         usecase
	lgr        logger
	validate   *validator.Validate
	translator ut.Translator
}

func newHandler(uc usecase, lgr logger) *Handler {
	validate, translator, err := httpserver.NewValidator()
	if err != nil {
		panic(err)
	}
	return &Handler{
		uc:         uc,
		lgr:        lgr,
		validate:   validate,
		translator: translator,
	}
}

func (h *Handler) FlashcardCreate(w http.ResponseWriter, r *http.Request) {
	var payload CreateFlashcardRequestPayload
	err := json.NewDecoder(r.Body).Decode(&payload)
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		h.lgr.Debug("handle flashcard create: decode payload: max bytes", "err", err)
		httpserver.WriteJSON(
			http.StatusRequestEntityTooLarge,
			httpserver.ErrorResponse{
				Code:        "payload_too_large",
				Description: "body request payload is too large",
			},
			w,
			h.lgr,
		)
		return
	}
	if err != nil {
		h.lgr.Debug("handle flashcard create: decode payload", "err", err)
		httpserver.WriteJSON(
			http.StatusBadRequest,
			httpserver.ErrorResponse{
				Code:        "payload_error",
				Description: "body request payload is incorrect",
			},
			w,
			h.lgr,
		)
		return
	}
	if err := h.validate.Struct(&payload); err != nil {
		ves, ok := errors.AsType[validator.ValidationErrors](err)
		if !ok {
			h.lgr.Error("handle flashcard create: validate payload: validation", "err", err)
			httpserver.WriteInternalServerError(w, h.lgr)
			return
		}
		h.lgr.Debug("handle flashcard create: validate payload", "err", err)
		httpserver.WriteJSON(
			http.StatusBadRequest,
			httpserver.ErrorResponse{
				Code: "validation_error",
				Description: fmt.Sprintf(
					"body request payload validation error: %s",
					httpserver.ValidationErrorMessage(ves, h.translator),
				),
			},
			w,
			h.lgr,
		)
		return
	}

	result, err := h.uc.Perform(r.Context(), createFlashcardInput{
		title:   payload.Title,
		content: payload.Content,
	})
	if err != nil {
		h.lgr.Error("handle flashcard create: service perform", "err", err)
		httpserver.WriteInternalServerError(w, h.lgr)
		return
	}

	httpserver.WriteJSON(
		http.StatusCreated,
		CreateFlashcardResponse{
			ID:        result.ID,
			Title:     payload.Title,
			Content:   payload.Content,
			CreatedAt: result.CreatedAt,
		},
		w,
		h.lgr,
	)
}

type CreateFlashcardRequestPayload struct {
	Title   string `json:"title"   validate:"notblank"`
	Content string `json:"content" validate:"notblank"`
}

type CreateFlashcardResponse struct {
	ID        int32     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}
