package auth

import "errors"

type clientType string

const (
	iosClientType     clientType = "ios"
	androidClientType clientType = "android"
)

type authProvider string

const (
	googleAuthProvider authProvider = "google"
)

type account struct {
	userID         string
	provider       string
	providerUserID string
	email          string
}

var (
	errRecordNotFound    = errors.New("record not found")
	errAccountExists     = errors.New("account already exists")
	errUnverifiedEmail   = errors.New("email is unverified")
	errInvalidClientType = errors.New("invalid client type")
	errInvalidIDToken    = errors.New("invalid id token")
	errExpiredIDToken    = errors.New("expired id token")
	errInvalidClaim      = errors.New("invalid jwt authentication claim")
)
