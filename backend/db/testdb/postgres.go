package testdb

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"gorm.io/gorm"

	"github.com/parmalt/backend/db"
)

// postgresImage é a imagem que todo pacote de teste de integração sobe.
// É a mesma do docker-compose.yml, para o teste rodar contra o que você roda.
const postgresImage = "postgres:16-alpine"

// Postgres sobe um container do PostgreSQL com todas as migrations
// aplicadas e guarda a conexão em target.
func Postgres(target **gorm.DB) Dependency {
	return func(ctx context.Context) (func(context.Context) error, error) {
		container, err := tcpostgres.Run(ctx, postgresImage,
			tcpostgres.WithDatabase("amigo_secreto_test"),
			tcpostgres.WithUsername("test"),
			tcpostgres.WithPassword("test"),
			tcpostgres.BasicWaitStrategies(),
		)
		if err != nil {
			return nil, fmt.Errorf("start postgres: %w", err)
		}

		dsn, err := container.ConnectionString(ctx, "sslmode=disable")
		if err != nil {
			_ = container.Terminate(ctx)
			return nil, fmt.Errorf("postgres connection string: %w", err)
		}

		handle, err := db.New(ctx, db.Options{DSN: dsn, ConnMaxLifetime: time.Minute})
		if err != nil {
			_ = container.Terminate(ctx)
			return nil, fmt.Errorf("connect to postgres: %w", err)
		}

		if err := applyMigrations(handle); err != nil {
			_ = db.Close(handle)
			_ = container.Terminate(ctx)
			return nil, err
		}

		*target = handle
		return func(ctx context.Context) error {
			if err := db.Close(handle); err != nil {
				return fmt.Errorf("close postgres pool: %w", err)
			}
			return container.Terminate(ctx)
		}, nil
	}
}

// applyMigrations roda as migrations do repositório em ordem de versão.
func applyMigrations(handle *gorm.DB) error {
	root, err := repoRoot()
	if err != nil {
		return err
	}

	files, err := filepath.Glob(filepath.Join(root, "db", "migrations", "*.sql"))
	if err != nil {
		return fmt.Errorf("list migrations: %w", err)
	}
	sort.Strings(files)

	for _, file := range files {
		statements, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", filepath.Base(file), err)
		}
		if err := handle.Exec(string(statements)).Error; err != nil {
			return fmt.Errorf("apply migration %s: %w", filepath.Base(file), err)
		}
	}
	return nil
}

// repoRoot sobe a partir do diretório atual até achar a raiz do módulo.
func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("working directory: %w", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("go.mod not found above the current directory")
		}
		dir = parent
	}
}
