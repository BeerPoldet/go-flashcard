package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
)

var (
	errInvalidIDToken = errors.New("invalid id token")
	errExpiredIDToken = errors.New("expired id token")
)

type Config struct {
	IOSClientID string
}

func NewConfig(
	iosClientID string,
) Config {
	return Config{
		IOSClientID: iosClientID,
	}
}

type service struct {
	conf         Config
	logger       logger
	oidcProvider *oidc.Provider
}

func newService(ctx context.Context, conf Config, logger logger) (*service, error) {
	provider, err := oidc.NewProvider(ctx, "https://accounts.google.com")
	if err != nil {
		return nil, fmt.Errorf("oidc provider: %w", err)
	}
	return &service{
		conf:         conf,
		logger:       logger,
		oidcProvider: provider,
	}, nil
}

type claimsPayload struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
}

func (s *service) OAuthGoogleVerify(ctx context.Context, idToken string) (*claimsPayload, error) {
	verifier := s.oidcProvider.Verifier(&oidc.Config{ClientID: s.conf.IOSClientID})
	idt, err := verifier.Verify(ctx, idToken)
	if err != nil {
		if _, ok := errors.AsType[*oidc.TokenExpiredError](err); ok {
			return nil, fmt.Errorf("%w: %w", errExpiredIDToken, err)
		}
		return nil, fmt.Errorf("%w: %w", errInvalidIDToken, err)
	}
	var claims claimsPayload
	err = idt.Claims(&claims)
	if err != nil {
		return nil, fmt.Errorf("id token claims: %w", err)
	}
	return &claims, nil
}
