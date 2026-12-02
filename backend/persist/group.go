package persist

import (
	"context"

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
