package usersessionupdate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/beerpoldet/flash-card-go/internal/adapters/authctx"
	"github.com/beerpoldet/flash-card-go/internal/adapters/httpserver"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

type usecase interface {
	Perform(
		ctx context.Context,
		input userSessionUpdateInput,
	) error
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

func (h *Handler) UserSessionUpdate(w http.ResponseWriter, r *http.Request) {
	authInfo, ok := authctx.AuthInfoFrom(r.Context())
	if !ok {
		httpserver.WriteJSON(
			http.StatusUnauthorized,
			httpserver.ErrorResponse{
				Code:        "unauthorized",
				Description: "the request is unauthorized",
			},
			w,
			h.lgr,
		)
		return
	}
	var payload UserSessionUpdateRequestPayload
	err := json.NewDecoder(r.Body).Decode(&payload)
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		h.lgr.Debug("handle user session update: decode payload: max bytes", "err", err)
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
		h.lgr.Debug("handle user session update: decode payload", "err", err)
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
			h.lgr.Error("handle user session update: validate payload: validation", "err", err)
			httpserver.WriteInternalServerError(w, h.lgr)
			return
		}
		h.lgr.Debug("handle user session update: validate payload", "err", err)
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

	err = h.uc.Perform(r.Context(), userSessionUpdateInput{
		firebaseCloudMessagingToken: payload.FirebaseCloudMessagingToken,
		sessionID:                   authInfo.SessionID,
	})
	if errors.Is(err, errSessionRevoked) {
		h.lgr.Debug("handle user session update: service perform", "err", err)
		httpserver.WriteJSON(
			http.StatusUnauthorized,
			httpserver.ErrorResponse{
				Code:        "unauthorized",
				Description: "the request is unauthorized",
			},
			w,
			h.lgr,
		)
		return
	}
	if err != nil {
		h.lgr.Error("handle user session update: service perform", "err", err)
		httpserver.WriteInternalServerError(w, h.lgr)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type UserSessionUpdateRequestPayload struct {
	FirebaseCloudMessagingToken string `json:"firebase_cloud_messaging_token" validate:"notblank,max=4096"`
}
