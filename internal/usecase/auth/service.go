package auth

import (
	"context"
	"crypto/rsa"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	accessTokenTTL = 15 * time.Minute
	jwtIssuer      = "flashcard-api"
)

var jwtSigningMethod = jwt.SigningMethodRS256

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

type db interface {
	selectAccountByProvider(
		ctx context.Context,
		provider string,
		providerUserID string,
	) (account, error)
	insertUserAccount(
		ctx context.Context,
		userAccount newUserAccount,
	) (account, error)
	updateAccountLastLogin(
		ctx context.Context,
		provider string,
		providerUserID string,
	) error
}

type oidcProvider interface {
	verify(
		ctx context.Context,
		client clientType,
		iosClientID string,
		idToken string,
	) (claimsPayload, error)
}

type service struct {
	conf         Config
	db           db
	logger       logger
	oidcProvider oidcProvider
	timer        timer
}

func newService(
	conf Config,
	db db,
	logger logger,
	oidcProvider oidcProvider,
	timer timer,
) *service {
	return &service{
		conf:         conf,
		db:           db,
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
	claims, err := s.oidcProvider.verify(ctx, client, s.conf.IOSClientID, idToken)
	if err != nil {
		return tokenResult{}, fmt.Errorf("oidc provider verify: %w", err)
	}
	if !claims.EmailVerified {
		return tokenResult{}, fmt.Errorf(
			"oidc provider claims with unverified email: %w",
			errUnverifiedEmail,
		)
	}
	existingAcc, err := s.db.selectAccountByProvider(ctx, string(googleAuthProvider), claims.Sub)
	var userID string
	switch {
	case errors.Is(err, errRecordNotFound):
		newAcc, err := s.db.insertUserAccount(
			ctx,
			newUserAccount{
				displayName:     claims.Name,
				avatarURL:       claims.Picture,
				provider:        string(googleAuthProvider),
				providerUserID:  claims.Sub,
				email:           claims.Email,
				emailVerifiedAt: s.timer.Now(),
			},
		)
		if err != nil {
			return tokenResult{}, fmt.Errorf(
				"insert user account: %w",
				err,
			)
		}
		userID = newAcc.userID

	case err != nil:
		return tokenResult{}, fmt.Errorf("select account by provider: %w", err)

	default:
		userID = existingAcc.userID
		if err := s.db.updateAccountLastLogin(
			ctx,
			string(googleAuthProvider),
			claims.Sub,
		); err != nil {
			s.logger.Warn("update account last login", "err", err)
		}
	}

	accessToken, err := issueAccessToken(s.conf.JWTPrivateKey, userID, s.timer.Now())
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
	userID string,
	now time.Time,
) (tokenResult, error) {
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		Issuer:    jwtIssuer,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
	}
	token, err := jwt.NewWithClaims(
		jwtSigningMethod,
		claims,
	).SignedString(privateKey)
	if err != nil {
		return tokenResult{}, err
	}
	return tokenResult{
		tokenType: "Bearer",
		token:     token,
		expiresIn: int(accessTokenTTL.Seconds()),
	}, nil
}

func (s *service) VerifyToken(
	tokenString string,
) (string, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(
		tokenString,
		&claims,
		func(*jwt.Token) (any, error) {
			return s.conf.JWTPublicKey, nil
		},
		jwt.WithValidMethods([]string{jwtSigningMethod.Name}),
		jwt.WithIssuer(jwtIssuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return "", fmt.Errorf("verify token: %w", err)
	}
	if claims.Subject == "" {
		return "", fmt.Errorf("verify token: no subject in claims: %w", errInvalidClaim)
	}

	return claims.Subject, nil
}
