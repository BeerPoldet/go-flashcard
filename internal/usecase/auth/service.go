package auth

import (
	"context"
	"crypto/rsa"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/golang-jwt/jwt/v5"
)

var (
	errInvalidIDToken = errors.New("invalid id token")
	errExpiredIDToken = errors.New("expired id token")
)

const accessTokenTTL = 15 * time.Minute

type Config struct {
	IOSClientID   string
	JWTPrivateKey *rsa.PrivateKey
	JWTPublicKey  *rsa.PublicKey
}

func NewConfig(
	iosClientID string,
	jwtPrivateKey *rsa.PrivateKey,
	jwtPublicKey *rsa.PublicKey,
) Config {
	return Config{
		IOSClientID:   iosClientID,
		JWTPrivateKey: jwtPrivateKey,
		JWTPublicKey:  jwtPublicKey,
	}
}

type service struct {
	conf         Config
	logger       logger
	oidcProvider *oidc.Provider
	timer        timer
}

func newService(
	ctx context.Context,
	conf Config,
	logger logger,
	timer timer,
) (*service, error) {
	provider, err := oidc.NewProvider(ctx, "https://accounts.google.com")
	if err != nil {
		return nil, fmt.Errorf("oidc provider: %w", err)
	}
	return &service{
		conf:         conf,
		logger:       logger,
		oidcProvider: provider,
		timer:        timer,
	}, nil
}

type claimsPayload struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
}

func (s *service) OAuthGoogleVerify(ctx context.Context, idToken string) (tokenResult, error) {
	verifier := s.oidcProvider.Verifier(&oidc.Config{ClientID: s.conf.IOSClientID})
	idt, err := verifier.Verify(ctx, idToken)
	if err != nil {
		if _, ok := errors.AsType[*oidc.TokenExpiredError](err); ok {
			return tokenResult{}, fmt.Errorf("%w: %w", errExpiredIDToken, err)
		}
		return tokenResult{}, fmt.Errorf("%w: %w", errInvalidIDToken, err)
	}
	var claims claimsPayload
	err = idt.Claims(&claims)
	if err != nil {
		return tokenResult{}, fmt.Errorf("id token claims: %w", err)
	}
	// TODO: Implement after user table
	accessToken, err := issueAccessToken(s.conf.JWTPrivateKey, 1, s.timer.Now())
	if err != nil {
		return tokenResult{}, fmt.Errorf("issue access token: %w", err)
	}
	return accessToken, nil
}

type tokenResult struct {
	tokenType string
	token     string
	expiresIn int
}

func issueAccessToken(
	privateKey *rsa.PrivateKey,
	userID int32,
	now time.Time,
) (tokenResult, error) {
	claims := jwt.RegisteredClaims{
		Subject:   strconv.Itoa(int(userID)),
		Issuer:    "flashcard-api",
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(privateKey)
	if err != nil {
		return tokenResult{}, err
	}
	return tokenResult{
		tokenType: "Bearer",
		token:     token,
		expiresIn: int(accessTokenTTL.Seconds()),
	}, nil
}
