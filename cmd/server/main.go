package main

import (
	"context"
	"net"
	"net/http"

	"github.com/beerpoldet/flash-card-go/internal/adapters/httpserver"
	"github.com/beerpoldet/flash-card-go/internal/adapters/logger"
	"github.com/beerpoldet/flash-card-go/internal/usecase/auth"
	"github.com/beerpoldet/flash-card-go/internal/usecase/flashcardlist"
	"github.com/jackc/pgx/v5/pgxpool"
)

const maxBodyBytes = 1 << 20 // 1 MB

func main() {
	logger := logger.NewLogger()

	config, err := loadConfig()
	if err != nil {
		logger.Error("loadConfig failed", "error", err)
		return
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, config.DB.ConnectionURI)
	if err != nil {
		logger.Error("create pgxpool failed", "error", err)
		return
	}
	defer pool.Close()

	mux := http.NewServeMux()
	flashcardlistHandler := flashcardlist.NewLiveHandler(pool, logger)
	mux.HandleFunc("GET /flashcards", flashcardlistHandler.FlashcardList)

	authConf := auth.NewConfig(config.Auth.GoogleOAuth.IOS.ClientID)
	authHandler, err := auth.NewLiveHandler(ctx, authConf, logger)
	if err != nil {
		logger.Error("initialize authHandler failed", "err", err)
		return
	}
	mux.HandleFunc("POST /auth/google", authHandler.OAuthGoogleVerify)

	listener, err := net.Listen("tcp", config.Server.Address)
	if err != nil {
		logger.Error("listen failed", "error", err)
		return
	}
	logger.Info("Starting server at", "address", "http://"+config.Server.Address)
	err = http.Serve(listener, httpserver.LimitBody(maxBodyBytes, mux))
	if err != nil {
		logger.Error("Server stopped", "err", err)
	}
}
