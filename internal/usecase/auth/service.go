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
	revokeUserSessionByDeviceId(
		ctx context.Context,
		deviceID string,
	) error
	insertUserSession(
		ctx context.Context,
		deviceID string,
		deviceName string,
		platform clientType,
		userID string,
	) (string, error)
	selectRefreshTokenForUpdate(
		ctx context.Context,
		jti string,
		userID string,
		sessionID string,
	) error
	insertRefreshToken(
		ctx context.Context,
		jti string,
		userID string,
		sessionID string,
		expiresAt time.Time,
	) error
	updateRefreshTokenUsedAt(
		ctx context.Context,
		jti string,
		userID string,
		sessionID string,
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
	deviceID string,
	deviceName string,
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
	var result authorizationResult
	err = s.db.withTrx(ctx, func(trx db) error {
		existingAcc, err := trx.selectAccountByProvider(ctx, string(googleAuthProvider), claims.Sub)
		now := s.timer.Now()
		var userID string
		var sessionID string
		switch {
		case errors.Is(err, errRecordNotFound):
			userID, err = trx.insertUser(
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
					userID:         userID,
					provider:       string(googleAuthProvider),
					providerUserID: claims.Sub,
					email:          claims.Email,
				},
			)
			if err != nil {
				return fmt.Errorf("insert account: %w", err)
			}
			sessionID, err = updateUserSession(
				ctx,
				trx,
				client,
				userID,
				deviceID,
				deviceName,
			)
			if err != nil {
				return fmt.Errorf("updateUserSession: %w", err)
			}

		case err != nil:
			return fmt.Errorf("select account by provider: %w", err)

		default:
			sessionID, err = updateUserSession(
				ctx,
				trx,
				client,
				existingAcc.userID,
				deviceID,
				deviceName,
			)
			if err != nil {
				return fmt.Errorf("updateUserSession: %w", err)
			}

			userID = existingAcc.userID
			if err := s.db.updateAccountLastLogin(
				ctx,
				string(googleAuthProvider),
				claims.Sub,
			); err != nil {
				s.logger.Warn("update account last login", "err", err)
			}
		}

		accessToken, err := issueAccessToken(s.conf.JWTPrivateKey, userID, sessionID, now)
		if err != nil {
			return fmt.Errorf("issue access token: %w", err)
		}

		refreshTokenJTI, err := s.generateRefreshTokenJTI()
		if err != nil {
			return fmt.Errorf("generate jti: %w", err)
		}
		refreshToken, err := issueRefreshToken(
			s.conf.JWTPrivateKey,
			refreshTokenJTI,
			userID,
			sessionID,
			now,
		)
		if err != nil {
			return fmt.Errorf("issue refresh token: %w", err)
		}

		if err := trx.insertRefreshToken(
			ctx,
			refreshTokenJTI,
			userID,
			sessionID,
			refreshToken.expiresAt,
		); err != nil {
			return fmt.Errorf("insert refresh token: %w", err)
		}
		result = authorizationResult{
			accessToken:  accessToken,
			refreshToken: refreshToken,
		}
		return nil
	})
	if err != nil {
		return authorizationResult{}, fmt.Errorf("with transaction: %w", err)
	}

	return result, nil
}

func updateUserSession(
	ctx context.Context,
	db db,
	client clientType,
	userID string,
	deviceID string,
	deviceName string,
) (string, error) {
	if err := db.revokeUserSessionByDeviceId(ctx, deviceID); err != nil {
		return "", fmt.Errorf("revokeUserSessionByDeviceId: %w", err)
	}
	id, err := db.insertUserSession(ctx, deviceID, deviceName, client, userID)
	if err != nil {
		return "", fmt.Errorf("insertUserSession: %w", err)
	}
	return id, nil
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
	Typ       string `json:"typ"`
	SessionID string `json:"session_id"`
	jwt.RegisteredClaims
}

func issueAccessToken(
	privateKey *rsa.PrivateKey,
	userID string,
	sessionID string,
	now time.Time,
) (token, error) {
	expiresAt := now.Add(accessTokenTTL)
	claims := tokenClaims{
		Typ:       jwtAccessTokenType,
		Subject:   userID,
		SessionID: sessionID,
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
	sessionID string,
	now time.Time,
) (token, error) {
	expiresAt := now.Add(refreshTokenTTL)
	claims := tokenClaims{
		Typ:       jwtRefreshTokenType,
		ID:        id,
		Subject:   userID,
		SessionID: sessionID,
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
) (tokenClaims, error) {
	claims, err := s.parseToken(tokenString)
	if err != nil {
		return tokenClaims{}, fmt.Errorf("verify token: %w", err)
	}
	if claims.Typ != jwtAccessTokenType {
		return tokenClaims{}, fmt.Errorf(
			"verify token: claims typ is not access token: %w",
			errInvalidClaim,
		)
	}

	return claims, nil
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
	accessToken, err := issueAccessToken(s.conf.JWTPrivateKey, userID, claims.SessionID, now)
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
		claims.SessionID,
		now,
	)
	if err != nil {
		return authorizationResult{}, fmt.Errorf("issue refresh token: %w", err)
	}

	if err := s.db.withTrx(ctx, func(trx db) error {
		if err := trx.selectRefreshTokenForUpdate(
			ctx,
			claims.ID,
			userID,
			claims.SessionID,
		); err != nil {
			return fmt.Errorf("select refresh token: %w", err)
		}
		if err := trx.updateRefreshTokenUsedAt(
			ctx,
			claims.ID,
			userID,
			claims.SessionID,
		); err != nil {
			return fmt.Errorf("update refresh token used at: %w", err)
		}
		if err := trx.insertRefreshToken(
			ctx,
			refreshTokenJTI,
			userID,
			claims.SessionID,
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
