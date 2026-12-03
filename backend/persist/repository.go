// Package persist grava e lê as entidades no PostgreSQL, uma struct por
// repositório.
package persist

import (
	"context"

	"gorm.io/gorm"

	"github.com/parmalt/backend/db"
)

// repository é a parte comum a todo repositório: a conexão com o banco e o
// jeito de chegar nela. Os repositórios embutem esse tipo.
type repository struct {
	handle *gorm.DB
}

// conn devolve a conexão a usar nesta chamada: a transação em curso, quando a
// chamada está dentro de db.Manager.WithTransaction, ou a conexão normal fora
// dela.
func (r repository) conn(ctx context.Context) *gorm.DB {
	return db.From(ctx, r.handle)
}
