package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/beerpoldet/flash-card-go/internal/adapters/authctx"
	"github.com/beerpoldet/flash-card-go/internal/adapters/httpserver"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

type usecase interface {
	OAuthGoogleVerify(
		ctx context.Context,
		client clientType,
		idToken string,
	) (tokenResult, error)

	VerifyToken(tokenString string) (string, error)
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
	IDToken    string `json:"id_token"    validate:"required"`
	ClientType string `json:"client_type" validate:"required,oneof=ios"`
}

func (h *Handler) OAuthGoogleVerify(w http.ResponseWriter, r *http.Request) {
	var payload oauthGoogleValidatePayload
	err := json.NewDecoder(r.Body).Decode(&payload)
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		h.logger.Debug("handle oauth google verify: decode payload: max bytes", "err", err)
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
		h.logger.Debug("handle oauth google verify: decode payload", "err", err)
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
			h.logger.Error("handle oauth google verify: validate payload: validation", "err", err)
			httpserver.WriteInternalServerError(w, h.logger)
			return
		}
		h.logger.Debug("handle oauth google verify: validate payload", "err", err)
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
	result, err := h.uc.OAuthGoogleVerify(
		r.Context(),
		clientType(payload.ClientType),
		payload.IDToken,
	)
	switch {
	case errors.Is(err, errInvalidClientType):
		h.logger.Debug("handle oauth google verify: invalid client type", "err", err)
		httpserver.WriteJSON(
			http.StatusBadRequest,
			httpserver.ErrorResponse{
				Code:        "invalid_client_type",
				Description: "client_type is not supported",
			},
			w,
			h.logger,
		)
		return

	case errors.Is(err, errExpiredIDToken):
		h.logger.Debug("handle oauth google verify: expired id token", "err", err)
		httpserver.WriteJSON(
			http.StatusUnauthorized,
			httpserver.ErrorResponse{
				Code:        "id_token_expired",
				Description: "failed to verify id token",
			},
			w,
			h.logger,
		)
		return

	case errors.Is(err, errInvalidIDToken):
		h.logger.Debug("handle oauth google verify: invalid id token", "err", err)
		httpserver.WriteJSON(
			http.StatusUnauthorized,
			httpserver.ErrorResponse{
				Code:        "id_token_invalid",
				Description: "failed to verify id token",
			},
			w,
			h.logger,
		)
		return

	case errors.Is(err, errUnverifiedEmail):
		h.logger.Debug("handle oauth google verify: unverified email", "err", err)
		httpserver.WriteJSON(
			http.StatusBadRequest,
			httpserver.ErrorResponse{
				Code:        "email_unverified",
				Description: "google account email isn't verified",
			},
			w,
			h.logger,
		)
		return

	case errors.Is(err, errAccountExists):
		h.logger.Debug("handle oauth google verify: account exists", "err", err)
		httpserver.WriteJSON(
			http.StatusConflict,
			httpserver.ErrorResponse{
				Code:        "account_exists",
				Description: "account already exists",
			},
			w,
			h.logger,
		)
		return

	case err != nil:
		h.logger.Error("handle oauth google verify failed", "err", err)
		httpserver.WriteInternalServerError(w, h.logger)
		return
	}
	httpserver.WriteJSON(
		http.StatusOK,
		oauthGoogleVerifyResponse{
			AccessToken: result.token,
			TokenType:   result.tokenType,
			ExpiresIn:   result.expiresIn,
		},
		w,
		h.logger,
	)
}

func (h *Handler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenString := r.Header.Get("Authorization")
		if tokenString == "" {
			httpserver.WriteJSON(
				http.StatusUnauthorized,
				httpserver.ErrorResponse{
					Code:        "unauthorized",
					Description: "missing authorization header",
				},
				w,
				h.logger,
			)
			return
		}
		scheme, token, ok := strings.Cut(tokenString, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") {
			httpserver.WriteJSON(
				http.StatusUnauthorized,
				httpserver.ErrorResponse{
					Code:        "unauthorized",
					Description: "bad token format",
				},
				w,
				h.logger,
			)
			return
		}

		userID, err := h.uc.VerifyToken(token)
		if err != nil {
			h.logger.Debug("auth middleware: verify token", "err", err)
			httpserver.WriteJSON(
				http.StatusUnauthorized,
				httpserver.ErrorResponse{
					Code:        "unauthorized",
					Description: "invalid or expired access token",
				},
				w,
				h.logger,
			)
			return
		}

		next.ServeHTTP(
			w,
			r.WithContext(
				authctx.WithAuthInfo(
					r.Context(), authctx.AuthInfo{UserID: userID}),
			),
		)
	})
}

type oauthGoogleVerifyResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}
