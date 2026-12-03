package db

import (
	"context"

	"gorm.io/gorm"
)

// txKey é a chave sob a qual a transação em curso viaja no contexto.
type txKey struct{}

// Manager roda uma unidade de trabalho: todos os repositórios chamados lá
// dentro compartilham a mesma transação.
type Manager struct {
	handle *gorm.DB
}

// NewManager cria o gerenciador de transação sobre a conexão informada.
func NewManager(handle *gorm.DB) *Manager {
	return &Manager{handle: handle}
}

// WithTransaction roda fn dentro de uma transação: comita no sucesso, desfaz
// no erro.
// Se já houver transação no contexto, reaproveita em vez de abrir outra.
func (m *Manager) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return fn(ctx)
	}
	return m.handle.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

// From devolve a transação presa ao contexto; sem ela, usa a conexão normal.
// É o que permite o mesmo repositório funcionar dentro e fora de transação.
func From(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx.WithContext(ctx)
	}
	return fallback.WithContext(ctx)
}
