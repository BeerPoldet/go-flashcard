package main

import (
	"crypto/rsa"
	"encoding/base64"

	"github.com/golang-jwt/jwt/v5"
	"github.com/ilyakaznacheev/cleanenv"
)

type config struct {
	Server struct {
		Address string `toml:"address" env:"SERVER_ADDRESS" env-default:":3000"`
	} `toml:"server"`

	DB struct {
		ConnectionURI string `toml:"connectionURI" env:"DB_CONNECTION_URI"`
	} `toml:"db"`

	Auth struct {
		JWT struct {
			PrivateKey string `toml:"privateKey" env:"AUTH_JWT_PRIVATE_KEY"`
			PublicKey  string `toml:"publicKey" env:"AUTH_JWT_PUBLIC_KEY"`
		} `toml:"jwt"`

		GoogleOAuth struct {
			IOS struct {
				ClientID string `toml:"clientId" env:"AUTH_GOOGLE_IOS_CLIENT_ID"`
			} `toml:"ios"`
		} `toml:"google"`
	} `toml:"auth"`
}

func loadConfig() (*config, error) {
	var cfg config
	if err := cleanenv.ReadConfig("config.server.toml", &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *config) getPrivateKey() (*rsa.PrivateKey, error) {
	bytes, err := base64.StdEncoding.DecodeString(c.Auth.JWT.PrivateKey)
	if err != nil {
		return nil, err
	}
	return jwt.ParseRSAPrivateKeyFromPEM(bytes)
}

func (c *config) getPublicKey() (*rsa.PublicKey, error) {
	bytes, err := base64.StdEncoding.DecodeString(c.Auth.JWT.PublicKey)
	if err != nil {
		return nil, err
	}
	return jwt.ParseRSAPublicKeyFromPEM(bytes)
}
