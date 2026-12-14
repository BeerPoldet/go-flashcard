package main

import (
	"context"
	"net"
	"net/http"

	"github.com/beerpoldet/flash-card-go/internal/adapters/httpserver"
	"github.com/beerpoldet/flash-card-go/internal/adapters/logger"
	"github.com/beerpoldet/flash-card-go/internal/adapters/timer"
	"github.com/beerpoldet/flash-card-go/internal/usecase/auth"
	"github.com/beerpoldet/flash-card-go/internal/usecase/flashcardcreate"
	"github.com/beerpoldet/flash-card-go/internal/usecase/flashcardlist"
	"github.com/jackc/pgx/v5/pgxpool"
)

const maxBodyBytes = 1 << 20 // 1 MB

func main() {
	lgr := logger.NewLogger()

	config, err := loadConfig()
	if err != nil {
		lgr.Error("loadConfig failed", "error", err)
		return
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, config.DB.ConnectionURI)
	if err != nil {
		lgr.Error("create pgxpool failed", "error", err)
		return
	}
	defer pool.Close()

	mux := http.NewServeMux()

	tim := timer.NewTimer()

	privateKey, err := config.getPrivateKey()
	if err != nil {
		lgr.Error("get private key", "error", err)
		return
	}
	publicKey, err := config.getPublicKey()
	if err != nil {
		lgr.Error("get public key", "error", err)
		return
	}
	authConf := auth.NewConfig(
		config.Auth.GoogleOAuth.IOS.ClientID,
		privateKey,
		publicKey,
	)
	authHandler, err := auth.NewHandlerLive(ctx, authConf, pool, lgr, tim)
	if err != nil {
		lgr.Error("initialize authHandler failed", "error", err)
		return
	}
	mux.HandleFunc("POST /auth/google", authHandler.OAuthGoogleVerify)
	mux.HandleFunc("POST /auth/refresh", authHandler.AuthRefresh)

	flashcardlistHandler := flashcardlist.NewHandlerLive(pool, lgr)
	mux.Handle("GET /flashcards", authHandler.AuthMiddleware(
		http.HandlerFunc(flashcardlistHandler.FlashcardList),
	))

	flashcardcreateHandler := flashcardcreate.NewHandlerLive(pool, lgr)
	mux.Handle("POST /flashcards", authHandler.AuthMiddleware(
		http.HandlerFunc(flashcardcreateHandler.FlashcardCreate),
	))

	listener, err := net.Listen("tcp", config.Server.Address)
	if err != nil {
		lgr.Error("listen failed", "error", err)
		return
	}
	lgr.Info("Starting server at", "address", "http://"+config.Server.Address)
	err = http.Serve(listener, httpserver.LimitBody(maxBodyBytes, mux))
	if err != nil {
		lgr.Error("Server stopped", "error", err)
	}
}
