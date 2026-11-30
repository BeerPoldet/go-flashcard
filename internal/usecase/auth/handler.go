package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/beerpoldet/flash-card-go/internal/adapters/httpserver"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

type usecase interface {
	OAuthGoogleVerify(ctx context.Context, idToken string) (*claimsPayload, error)
}

type Handler struct {
	uc         usecase
	logger     logger
	validate   *validator.Validate
	translator ut.Translator
}

func newHandler(uc usecase, logger logger) *Handler {
	validate, translator, err := httpserver.NewValidator()
	if err != nil {
		panic(err)
	}
	return &Handler{
		uc:         uc,
		logger:     logger,
		validate:   validate,
		translator: translator,
	}
}

type oauthGoogleValidatePayload struct {
	IDToken string `json:"id_token" validate:"required"`
}

func (h *Handler) OAuthGoogleVerify(w http.ResponseWriter, r *http.Request) {
	var payload oauthGoogleValidatePayload
	err := json.NewDecoder(r.Body).Decode(&payload)
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		h.logger.Debug("decode payload:", "err", err)
		httpserver.WriteJSON(
			http.StatusRequestEntityTooLarge,
			httpserver.ErrorResponse{
				Code:        "payload_too_large",
				Description: "body request payload is too large",
			},
			w,
			h.logger,
		)
		return
	}
	if err != nil {
		h.logger.Debug("decode payload:", "err", err)
		httpserver.WriteJSON(
			http.StatusBadRequest,
			httpserver.ErrorResponse{
				Code:        "payload_error",
				Description: "body request payload is incorrect",
			},
			w,
			h.logger,
		)
		return
	}
	if err := h.validate.Struct(&payload); err != nil {
		ves, ok := errors.AsType[validator.ValidationErrors](err)
		if !ok {
			h.logger.Error("validate.Struct:", "err", err)
			httpserver.WriteInternalServerError(w, h.logger)
			return
		}
		h.logger.Debug("validation payload:", "err", err)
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
			h.logger,
		)
		return
	}
	claims, err := h.uc.OAuthGoogleVerify(r.Context(), payload.IDToken)
	if err != nil {
		switch {
		case errors.Is(err, errExpiredIDToken):
			httpserver.WriteJSON(
				http.StatusUnauthorized,
				httpserver.ErrorResponse{
					Code:        "id_token_expired",
					Description: "failed to verify id token",
				},
				w,
				h.logger,
			)
		case errors.Is(err, errInvalidIDToken):
			httpserver.WriteJSON(
				http.StatusUnauthorized,
				httpserver.ErrorResponse{
					Code:        "id_token_invalid",
					Description: "failed to verify id token",
				},
				w,
				h.logger,
			)
		default:
			httpserver.WriteInternalServerError(w, h.logger)
		}
		return
	}
	httpserver.WriteJSON(
		http.StatusOK,
		oauthGoogleVerifyResponse{
			Sub:           claims.Sub,
			Email:         claims.Email,
			EmailVerified: claims.EmailVerified,
		},
		w,
		h.logger,
	)
}

type oauthGoogleVerifyResponse struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
}
