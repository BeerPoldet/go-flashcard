package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
)

type oidcProviderLive struct {
	oidcProvider *oidc.Provider
}

type claimsPayload struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
}

var (
	errInvalidClientType = errors.New("invalid client type")
	errInvalidIDToken    = errors.New("invalid id token")
	errExpiredIDToken    = errors.New("expired id token")
)

func newOIDCProviderLive(ctx context.Context) (*oidcProviderLive, error) {
	provider, err := oidc.NewProvider(ctx, "https://accounts.google.com")
	if err != nil {
		return nil, fmt.Errorf("oidc provider: %w", err)
	}
	return &oidcProviderLive{
		oidcProvider: provider,
	}, nil
}

func (l *oidcProviderLive) verifyClaim(
	ctx context.Context,
	client clientType,
	iosClientID string,
	idToken string,
) (claimsPayload, error) {
	var clientID string
	switch client {
	case iosClientType:
		clientID = iosClientID
	default:
		return claimsPayload{}, errInvalidClientType
	}
	verifier := l.oidcProvider.Verifier(&oidc.Config{ClientID: clientID})
	idt, err := verifier.Verify(ctx, idToken)
	if err != nil {
		if _, ok := errors.AsType[*oidc.TokenExpiredError](err); ok {
			return claimsPayload{}, fmt.Errorf("%w: %w", errExpiredIDToken, err)
		}
		return claimsPayload{}, fmt.Errorf("%w: %w", errInvalidIDToken, err)
	}
	var claims claimsPayload
	err = idt.Claims(&claims)
	if err != nil {
		return claimsPayload{}, fmt.Errorf("id token claims: %w", err)
	}
	return claims, nil
}
