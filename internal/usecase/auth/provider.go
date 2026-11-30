package auth

import "context"

func NewLiveHandler(ctx context.Context, conf Config, logger logger) (*Handler, error) {
	uc, err := newService(ctx, conf, logger)
	if err != nil {
		return nil, err
	}
	return newHandler(uc, logger), nil
}
