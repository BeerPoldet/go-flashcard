package auth

import (
	"context"
	"crypto/rsa"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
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

type oidcProvider interface {
	verifyClaim(
		ctx context.Context,
		client clientType,
		iosClientID string,
		idToken string,
	) (claimsPayload, error)
}

type service struct {
	conf         Config
	logger       logger
	oidcProvider oidcProvider
	timer        timer
}

func newService(
	conf Config,
	logger logger,
	oidcProvider oidcProvider,
	timer timer,
) *service {
	return &service{
		conf:         conf,
		logger:       logger,
		oidcProvider: oidcProvider,
		timer:        timer,
	}
}

func (s *service) OAuthGoogleVerify(
	ctx context.Context,
	client clientType,
	idToken string,
) (tokenResult, error) {
	_, err := s.oidcProvider.verifyClaim(ctx, client, s.conf.IOSClientID, idToken)
	if err != nil {
		return tokenResult{}, fmt.Errorf("verify claims: %w", err)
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
