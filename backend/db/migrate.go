package db

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"gorm.io/gorm"
)

// migrationFiles embute os .sql no binário. Em produção não existe a pasta do
// repositório nem psql: o schema viaja dentro da própria imagem.
//
//go:embed migrations/*.sql
var migrationFiles embed.FS

// migrationsDir é a pasta embutida acima.
const migrationsDir = "migrations"

// migrationLockKey identifica o advisory lock que serializa as migrations.
// É só um número fixo, combinado entre as instâncias da API.
const migrationLockKey = 8125104

// schemaMigrations guarda o que já foi aplicado. É a tabela que faz o
// `Migrate` poder rodar a cada subida sem repetir nada.
const schemaMigrations = `
CREATE TABLE IF NOT EXISTS schema_migrations (
	name       TEXT PRIMARY KEY,
	applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
)`

// Migrate aplica as migrations que faltam, em ordem de nome, e devolve os
// nomes do que aplicou. Rodar com tudo aplicado não faz nada.
//
// Tudo corre numa transação só, com um advisory lock no começo: duas
// instâncias subindo ao mesmo tempo não aplicam o mesmo arquivo duas vezes —
// a segunda espera a primeira e então não acha nada pendente. Se um arquivo
// falhar no meio, a transação desfaz o lote inteiro e o lock cai com ela.
func Migrate(ctx context.Context, handle *gorm.DB) ([]string, error) {
	pending, err := migrationNames()
	if err != nil {
		return nil, err
	}

	var applied []string

	err = handle.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", migrationLockKey).Error; err != nil {
			return fmt.Errorf("db: lock migrations: %w", err)
		}
		if err := tx.Exec(schemaMigrations).Error; err != nil {
			return fmt.Errorf("db: create schema_migrations: %w", err)
		}

		done, err := appliedNames(tx)
		if err != nil {
			return err
		}

		for _, name := range pending {
			if _, ok := done[name]; ok {
				continue
			}
			if err := applyMigration(tx, name); err != nil {
				return err
			}
			applied = append(applied, name)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return applied, nil
}

// migrationNames lista os arquivos embutidos em ordem: é o nome que define a
// ordem, por isso eles começam com número (001_, 002_...).
func migrationNames() ([]string, error) {
	entries, err := fs.ReadDir(migrationFiles, migrationsDir)
	if err != nil {
		return nil, fmt.Errorf("db: list migrations: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)

	if len(names) == 0 {
		return nil, fmt.Errorf("db: no migration found in %s/", migrationsDir)
	}
	return names, nil
}

// appliedNames lê o que já está em schema_migrations.
func appliedNames(tx *gorm.DB) (map[string]struct{}, error) {
	var names []string
	if err := tx.Raw("SELECT name FROM schema_migrations").Scan(&names).Error; err != nil {
		return nil, fmt.Errorf("db: read schema_migrations: %w", err)
	}

	done := make(map[string]struct{}, len(names))
	for _, name := range names {
		done[name] = struct{}{}
	}
	return done, nil
}

// applyMigration roda um arquivo e anota que ele entrou.
func applyMigration(tx *gorm.DB, name string) error {
	body, err := migrationFiles.ReadFile(migrationsDir + "/" + name)
	if err != nil {
		return fmt.Errorf("db: read migration %s: %w", name, err)
	}

	if err := tx.Exec(string(body)).Error; err != nil {
		return fmt.Errorf("db: apply migration %s: %w", name, err)
	}
	if err := tx.Exec("INSERT INTO schema_migrations (name) VALUES (?)", name).Error; err != nil {
		return fmt.Errorf("db: record migration %s: %w", name, err)
	}

	return nil
}
