package authctx

import "context"

type authCtxKey struct{}

type AuthInfo struct {
	UserID    string
	SessionID string
}

func WithAuthInfo(ctx context.Context, authInfo AuthInfo) context.Context {
	return context.WithValue(ctx, authCtxKey{}, authInfo)
}

func AuthInfoFrom(ctx context.Context) (AuthInfo, bool) {
	info, ok := ctx.Value(authCtxKey{}).(AuthInfo)
	return info, ok
}
