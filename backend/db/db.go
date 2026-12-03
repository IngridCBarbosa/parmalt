// Package db abre a conexão com o PostgreSQL, guarda os dados e reúne
// tudo que é do banco: migrations em migrations/ e os repositórios aqui.
package db

import (
	"context"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// Options ajusta o pool de conexões e a verbosidade do gorm.
type Options struct {
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	// ConnMaxIdleTime descarta a conexão que ficou tempo demais sem uso.
	// Importa em banco que hiberna (o plano free do Neon desliga a instância
	// depois de 5 minutos parada): a conexão guardada morre com ela, e é
	// melhor abrir outra do que descobrir isso no meio de um pedido.
	ConnMaxIdleTime time.Duration
	LogSQL          bool
}

// defaults preenche o que não foi informado com valores razoáveis.
func (o Options) defaults() Options {
	if o.MaxOpenConns <= 0 {
		o.MaxOpenConns = 25
	}
	if o.MaxIdleConns <= 0 {
		o.MaxIdleConns = 5
	}
	if o.ConnMaxLifetime <= 0 {
		o.ConnMaxLifetime = time.Hour
	}
	if o.ConnMaxIdleTime <= 0 {
		o.ConnMaxIdleTime = 4 * time.Minute
	}
	return o
}

// New abre a conexão com o PostgreSQL e confere que ela responde.
func New(ctx context.Context, opts Options) (*gorm.DB, error) {
	opts = opts.defaults()

	level := gormlogger.Silent
	if opts.LogSQL {
		level = gormlogger.Info
	}

	handle, err := gorm.Open(postgres.Open(opts.DSN), &gorm.Config{
		Logger:                 gormlogger.Default.LogMode(level),
		SkipDefaultTransaction: true,
		TranslateError:         true,
		NowFunc:                func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		return nil, fmt.Errorf("db: open: %w", err)
	}

	sqlDB, err := handle.DB()
	if err != nil {
		return nil, fmt.Errorf("db: sql handle: %w", err)
	}
	sqlDB.SetMaxOpenConns(opts.MaxOpenConns)
	sqlDB.SetMaxIdleConns(opts.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(opts.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(opts.ConnMaxIdleTime)

	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("db: ping: %w", err)
	}

	return handle, nil
}

// Close libera o pool de conexões.
func Close(handle *gorm.DB) error {
	sqlDB, err := handle.DB()
	if err != nil {
		return fmt.Errorf("db: sql handle: %w", err)
	}
	return sqlDB.Close()
}
