package app

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/parmalt/backend/db"
	"github.com/parmalt/backend/persist"
	"github.com/parmalt/backend/usecase"
)

// Run sobe o servidor HTTP e o encerra de forma controlada ao receber
// Ctrl+C (Windows/Linux) ou SIGTERM (Linux/containers).
func Run() error {
	cfg := LoadConfig()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Sem banco a API não serve para nada, então falha logo, com erro claro.
	conn, err := db.New(ctx, db.Options{DSN: cfg.DatabaseURL})
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(conn); err != nil {
			logger.Error("failed to close the database connection", "error", err)
		}
	}()
	logger.Info("connected to the database")

	transaction := db.NewManager(conn)
	groups := persist.NewGroupRepository(conn)
	participants := persist.NewParticipantRepository(conn)
	createGroup := usecase.NewCreateGroup(transaction, groups, participants)
	getGroup := usecase.NewGetGroup(groups, participants)
	drawFriend := usecase.NewDrawFriend(transaction, groups, participants)
	getResult := usecase.NewGetResult(groups, participants)

	server := &http.Server{
		Addr:         net.JoinHostPort("", cfg.Port),
		Handler:      NewRouter(logger, createGroup, getGroup, drawFriend, getResult),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("server started", "address", "http://localhost:"+cfg.Port, "env", cfg.Env)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		logger.Info("shutting down the server")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return server.Shutdown(shutdownCtx)
}
