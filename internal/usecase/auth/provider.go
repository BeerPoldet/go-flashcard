package auth

import (
	"context"
	"fmt"
)

func NewHandlerLive(
	ctx context.Context,
	conf Config,
	logger logger,
	timer timer,
) (*Handler, error) {
	provider, err := newOIDCProviderLive(ctx)
	if err != nil {
		return nil, fmt.Errorf("oidc provider: %w", err)
	}
	uc := newService(conf, logger, provider, timer)
	return newHandler(uc, logger), nil
}
