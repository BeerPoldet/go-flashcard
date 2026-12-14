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
	accessTokenTTL      = 15 * time.Minute
	refreshTokenTTL     = 30 * 24 * time.Hour
	jwtIssuer           = "flashcard-api"
	jwtAccessTokenType  = "access"
	jwtRefreshTokenType = "refresh"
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
	withTrx(
		ctx context.Context,
		cb func(db db) error,
	) error
	selectAccountByProvider(
		ctx context.Context,
		provider string,
		providerUserID string,
	) (account, error)
	insertUser(
		ctx context.Context,
		user newUser,
	) (string, error)
	insertAccount(
		ctx context.Context,
		acc newAccount,
	) (account, error)
	updateAccountLastLogin(
		ctx context.Context,
		provider string,
		providerUserID string,
	) error
	selectRefreshTokenForUpdate(
		ctx context.Context,
		jti string,
		userID string,
	) error
	insertRefreshToken(
		ctx context.Context,
		jti string,
		userID string,
		expiresAt time.Time,
	) error
	updateRefreshTokenUsedAt(
		ctx context.Context,
		jti string,
		userID string,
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

type crypto interface {
	generateString(digits int) (string, error)
}

type service struct {
	conf         Config
	crypto       crypto
	db           db
	logger       logger
	oidcProvider oidcProvider
	timer        timer
}

func newService(
	conf Config,
	crypto crypto,
	db db,
	logger logger,
	oidcProvider oidcProvider,
	timer timer,
) *service {
	return &service{
		conf:         conf,
		crypto:       crypto,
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
) (authorizationResult, error) {
	claims, err := s.oidcProvider.verify(ctx, client, s.conf.IOSClientID, idToken)
	if err != nil {
		return authorizationResult{}, fmt.Errorf("oidc provider verify: %w", err)
	}
	if !claims.EmailVerified {
		return authorizationResult{}, fmt.Errorf(
			"oidc provider claims with unverified email: %w",
			errUnverifiedEmail,
		)
	}
	existingAcc, err := s.db.selectAccountByProvider(ctx, string(googleAuthProvider), claims.Sub)
	now := s.timer.Now()
	var userID string
	switch {
	case errors.Is(err, errRecordNotFound):
		err := s.db.withTrx(ctx, func(trx db) error {
			uid, err := trx.insertUser(
				ctx,
				newUser{
					displayName:     claims.Name,
					avatarURL:       claims.Picture,
					email:           claims.Email,
					emailVerifiedAt: now,
				},
			)
			if err != nil {
				return fmt.Errorf("insert user: %w", err)
			}
			_, err = trx.insertAccount(
				ctx,
				newAccount{
					userID:         uid,
					provider:       string(googleAuthProvider),
					providerUserID: claims.Sub,
					email:          claims.Email,
				},
			)
			if err != nil {
				return fmt.Errorf("insert account: %w", err)
			}
			userID = uid
			return nil
		})
		if err != nil {
			return authorizationResult{}, fmt.Errorf("with transaction: %w", err)
		}

	case err != nil:
		return authorizationResult{}, fmt.Errorf("select account by provider: %w", err)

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

	accessToken, err := issueAccessToken(s.conf.JWTPrivateKey, userID, now)
	if err != nil {
		return authorizationResult{}, fmt.Errorf("issue access token: %w", err)
	}

	refreshTokenJTI, err := s.generateRefreshTokenJTI()
	if err != nil {
		return authorizationResult{}, fmt.Errorf("generate jti: %w", err)
	}
	refreshToken, err := issueRefreshToken(
		s.conf.JWTPrivateKey,
		refreshTokenJTI,
		userID,
		now,
	)
	if err != nil {
		return authorizationResult{}, fmt.Errorf("issue refresh token: %w", err)
	}

	if err := s.db.insertRefreshToken(
		ctx,
		refreshTokenJTI,
		userID,
		refreshToken.expiresAt,
	); err != nil {
		return authorizationResult{}, fmt.Errorf("insert refresh token: %w", err)
	}

	return authorizationResult{
		accessToken:  accessToken,
		refreshToken: refreshToken,
	}, nil
}

func (s *service) generateRefreshTokenJTI() (string, error) {
	refreshTokenJTI, err := s.crypto.generateString(32)
	if err != nil {
		return "", err
	}
	return refreshTokenJTI, nil
}

type authorizationResult struct {
	accessToken  token
	refreshToken token
}

type token struct {
	tokenType string
	token     string
	expiresIn int
	expiresAt time.Time
}

type tokenClaims struct {
	Typ string `json:"typ"`
	jwt.RegisteredClaims
}

func issueAccessToken(
	privateKey *rsa.PrivateKey,
	userID string,
	now time.Time,
) (token, error) {
	expiresAt := now.Add(accessTokenTTL)
	claims := tokenClaims{
		Typ:       jwtAccessTokenType,
		Subject:   userID,
		Issuer:    jwtIssuer,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}
	tok, err := jwt.NewWithClaims(
		jwtSigningMethod,
		claims,
	).SignedString(privateKey)
	if err != nil {
		return token{}, err
	}
	return token{
		tokenType: "Bearer",
		token:     tok,
		expiresIn: int(accessTokenTTL.Seconds()),
		expiresAt: expiresAt,
	}, nil
}

func issueRefreshToken(
	privateKey *rsa.PrivateKey,
	id string,
	userID string,
	now time.Time,
) (token, error) {
	expiresAt := now.Add(refreshTokenTTL)
	claims := tokenClaims{
		Typ:       jwtRefreshTokenType,
		ID:        id,
		Subject:   userID,
		Issuer:    jwtIssuer,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}
	tok, err := jwt.NewWithClaims(
		jwtSigningMethod,
		claims,
	).SignedString(privateKey)
	if err != nil {
		return token{}, err
	}
	return token{
		tokenType: "Bearer",
		token:     tok,
		expiresIn: int(refreshTokenTTL.Seconds()),
		expiresAt: expiresAt,
	}, nil
}

func (s *service) VerifyToken(
	tokenString string,
) (string, error) {
	claims, err := s.parseToken(tokenString)
	if err != nil {
		return "", fmt.Errorf("verify token: %w", err)
	}
	if claims.Typ != jwtAccessTokenType {
		return "", fmt.Errorf("verify token: claims typ is not access token: %w", errInvalidClaim)
	}

	return claims.Subject, nil
}

func (s *service) RefreshToken(
	ctx context.Context,
	tokenString string,
) (authorizationResult, error) {
	claims, err := s.parseToken(tokenString)
	if err != nil {
		return authorizationResult{}, fmt.Errorf("refresh token: %w", err)
	}
	if claims.Typ != jwtRefreshTokenType {
		return authorizationResult{}, fmt.Errorf(
			"refresh token: claims typ is not refresh token: %w",
			errInvalidClaim,
		)
	}
	userID := claims.Subject
	now := s.timer.Now()
	accessToken, err := issueAccessToken(s.conf.JWTPrivateKey, userID, now)
	if err != nil {
		return authorizationResult{}, fmt.Errorf("issue access token: %w", err)
	}
	refreshTokenJTI, err := s.generateRefreshTokenJTI()
	if err != nil {
		return authorizationResult{}, fmt.Errorf("generate jti: %w", err)
	}
	refreshToken, err := issueRefreshToken(
		s.conf.JWTPrivateKey,
		refreshTokenJTI,
		userID,
		now,
	)
	if err != nil {
		return authorizationResult{}, fmt.Errorf("issue refresh token: %w", err)
	}

	if err := s.db.withTrx(ctx, func(trx db) error {
		if err := trx.selectRefreshTokenForUpdate(ctx, claims.ID, userID); err != nil {
			return fmt.Errorf("select refresh token: %w", err)
		}
		if err := trx.updateRefreshTokenUsedAt(ctx, claims.ID, userID); err != nil {
			return fmt.Errorf("update refresh token used at: %w", err)
		}
		if err := trx.insertRefreshToken(
			ctx,
			refreshTokenJTI,
			userID,
			refreshToken.expiresAt,
		); err != nil {
			return fmt.Errorf("insert refresh token: %w", err)
		}
		return nil
	}); err != nil {
		return authorizationResult{}, fmt.Errorf("db with transaction: %w", err)
	}
	return authorizationResult{
		accessToken:  accessToken,
		refreshToken: refreshToken,
	}, nil
}

func (s *service) parseToken(tokenString string) (tokenClaims, error) {
	var claims tokenClaims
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
		return tokenClaims{}, fmt.Errorf("parse token: %w: %w", errInvalidClaim, err)
	}
	if claims.Subject == "" {
		return tokenClaims{}, fmt.Errorf(
			"parse token: no subject in claims: %w",
			errInvalidClaim,
		)
	}
	return claims, nil
}
