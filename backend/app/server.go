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

	"gorm.io/gorm"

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

	if err := migrate(ctx, logger, cfg, conn); err != nil {
		return err
	}

	transaction := db.NewManager(conn)
	groups := persist.NewGroupRepository(conn)
	participants := persist.NewParticipantRepository(conn)
	createGroup := usecase.NewCreateGroup(transaction, groups, participants)
	getGroup := usecase.NewGetGroup(groups, participants)
	drawFriend := usecase.NewDrawFriend(transaction, groups, participants)
	getResult := usecase.NewGetResult(groups, participants)

	server := &http.Server{
		Addr:         net.JoinHostPort("", cfg.Port),
		Handler:      NewRouter(logger, cfg, createGroup, getGroup, drawFriend, getResult),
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

// migrate aplica as migrations pendentes antes de a API aceitar requisição.
// Com RUN_MIGRATIONS=false a API sobe sem tocar no schema, para quando as
// migrations rodam em outro passo do deploy.
func migrate(ctx context.Context, logger *slog.Logger, cfg Config, conn *gorm.DB) error {
	if !cfg.RunMigrations {
		logger.Info("skipping migrations", "reason", "RUN_MIGRATIONS=false")
		return nil
	}

	applied, err := db.Migrate(ctx, conn)
	if err != nil {
		return err
	}

	if len(applied) == 0 {
		logger.Info("database schema is up to date")
		return nil
	}
	logger.Info("migrations applied", "files", applied)
	return nil
}
