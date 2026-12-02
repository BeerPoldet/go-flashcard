package auth

import (
	"context"
)

func NewLiveHandler(
	ctx context.Context,
	conf Config,
	logger logger,
	timer timer,
) (*Handler, error) {
	uc, err := newService(ctx, conf, logger, timer)
	if err != nil {
		return nil, err
	}
	return newHandler(uc, logger), nil
}
