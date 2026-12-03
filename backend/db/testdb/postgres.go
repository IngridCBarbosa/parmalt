package testdb

import (
	"context"
	"fmt"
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

		// As migrations são as mesmas da produção, pelo mesmo runner.
		if _, err := db.Migrate(ctx, handle); err != nil {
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
