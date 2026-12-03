package persist

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/parmalt/backend/entity"
)

// GroupRepository guarda grupos.
type GroupRepository struct {
	repository
}

// NewGroupRepository constrói o repositório de grupos.
func NewGroupRepository(conn *gorm.DB) *GroupRepository {
	return &GroupRepository{repository{handle: conn}}
}

// Create insere um grupo. Dentro de db.Manager.WithTransaction, entra na
// transação em curso.
func (r *GroupRepository) Create(ctx context.Context, group entity.Group) error {
	err := r.conn(ctx).Create(&group).Error
	return translateError("create group", err)
}

// FindByLinkToken busca o grupo pelo código que vai na URL de participar.
// Devolve ErrGroupNotFound quando o link não existe.
func (r *GroupRepository) FindByLinkToken(ctx context.Context, token string) (entity.Group, error) {
	return r.findByLinkToken(ctx, token, false)
}

// LockByLinkToken acha o grupo do link e tranca a linha dele até o fim da
// transação (SELECT ... FOR UPDATE). É o que põe os cliques em "sortear" de
// um mesmo grupo em fila: sem a trava, duas pessoas leem a mesma lista ao
// mesmo tempo e podem tirar o mesmo nome.
//
// Só serve dentro de db.Manager.WithTransaction: fora de transação o banco
// solta a trava no fim do próprio SELECT, e aí ela não protege nada.
func (r *GroupRepository) LockByLinkToken(ctx context.Context, token string) (entity.Group, error) {
	return r.findByLinkToken(ctx, token, true)
}

// findByLinkToken é a consulta das duas acima; lock diz se ela tranca a linha.
func (r *GroupRepository) findByLinkToken(ctx context.Context, token string, lock bool) (entity.Group, error) {
	operation := "find group by link_token"

	query := r.conn(ctx)
	if lock {
		operation = "lock group by link_token"
		query = query.Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate})
	}

	var group entity.Group

	err := query.First(&group, "link_token = ?", token).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Group{}, ErrGroupNotFound
	}
	if err != nil {
		return entity.Group{}, translateError(operation, err)
	}

	return group, nil
}
