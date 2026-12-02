package persist

import (
	"context"
	"errors"

	"gorm.io/gorm"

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

// Create insere um grupo. Dentro de db.Manager.Do, entra na transação em curso.
func (r *GroupRepository) Create(ctx context.Context, group entity.Group) error {
	err := r.conn(ctx).Create(&group).Error
	return translateError("create group", err)
}

// FindByLinkToken busca o grupo pelo código que vai na URL de participar.
// Devolve ErrGroupNotFound quando o link não existe.
func (r *GroupRepository) FindByLinkToken(ctx context.Context, token string) (entity.Group, error) {
	var group entity.Group

	err := r.conn(ctx).First(&group, "link_token = ?", token).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Group{}, ErrGroupNotFound
	}
	if err != nil {
		return entity.Group{}, translateError("find group by link_token", err)
	}

	return group, nil
}
