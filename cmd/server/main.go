package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/beerpoldet/flash-card-go/internal/adapters/httpserver"
	"github.com/beerpoldet/flash-card-go/internal/adapters/logger"
	"github.com/beerpoldet/flash-card-go/internal/adapters/timer"
	"github.com/beerpoldet/flash-card-go/internal/usecase/auth"
	"github.com/beerpoldet/flash-card-go/internal/usecase/flashcardcreate"
	"github.com/beerpoldet/flash-card-go/internal/usecase/flashcardlist"
	"github.com/beerpoldet/flash-card-go/internal/usecase/usersessionupdate"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	lgr := logger.NewLogger()
	if err := run(lgr); err != nil {
		lgr.Error("server run failed", "error", err)
		os.Exit(1)
	}
}

func run(lgr *slog.Logger) error {
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("loadConfig failed: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := pgxpool.New(ctx, cfg.DB.ConnectionURI)
	if err != nil {
		return fmt.Errorf("create pgxpool failed: %w", err)
	}
	defer pool.Close()

	mux := http.NewServeMux()

	tim := timer.NewTimer()

	privateKey, err := cfg.getPrivateKey()
	if err != nil {
		return fmt.Errorf("get private key: %w", err)
	}
	publicKey, err := cfg.getPublicKey()
	if err != nil {
		return fmt.Errorf("get public key: %w", err)
	}
	authConf := auth.NewConfig(
		cfg.Auth.GoogleOAuth.IOS.ClientID,
		privateKey,
		publicKey,
	)
	authHandler, err := auth.NewHandlerLive(ctx, authConf, pool, lgr, tim)
	if err != nil {
		return fmt.Errorf("initialize authHandler failed: %w", err)
	}
	mux.HandleFunc("POST /auth/google", authHandler.OAuthGoogleVerify)
	mux.HandleFunc("POST /auth/refresh", authHandler.AuthRefresh)

	usersessionupdateHandler := usersessionupdate.NewHandlerLive(pool, lgr)
	mux.Handle("PATCH /user-sessions", authHandler.AuthMiddleware(
		http.HandlerFunc(usersessionupdateHandler.UserSessionUpdate),
	))

	flashcardlistHandler := flashcardlist.NewHandlerLive(pool, lgr)
	mux.Handle("GET /flashcards", authHandler.AuthMiddleware(
		http.HandlerFunc(flashcardlistHandler.FlashcardList),
	))

	flashcardcreateHandler := flashcardcreate.NewHandlerLive(pool, lgr)
	mux.Handle("POST /flashcards", authHandler.AuthMiddleware(
		http.HandlerFunc(flashcardcreateHandler.FlashcardCreate),
	))

	listener, err := net.Listen("tcp", cfg.Server.Address)
	if err != nil {
		return fmt.Errorf("listen failed: %w", err)
	}
	lgr.Info("Starting server at", "address", "http://"+cfg.Server.Address)
	srv := http.Server{
		Addr: cfg.Server.Address,
		Handler: http.TimeoutHandler(
			httpserver.LimitBody(1<<20, mux),
			10*time.Second,
			"request timeout",
		),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	errChan := make(chan error, 1)
	go func() {
		errChan <- srv.Serve(listener)
	}()
	select {
	case err := <-errChan:
		return fmt.Errorf("server stopped: %w", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server shutdown: %w", err)
	}
	return nil
}
