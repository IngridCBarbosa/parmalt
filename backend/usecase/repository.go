package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/parmalt/backend/entity"
)

// O que os casos de uso precisam de fora: uma interface por colaborador, não
// uma por função. Quem implementa é o persist; nos testes, um falso.

// UnitOfWork roda uma função de modo que todos os repositórios chamados lá
// dentro compartilhem a mesma transação.
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// GroupRepository é o repositório de grupos.
type GroupRepository interface {
	Create(ctx context.Context, group entity.Group) error
	FindByLinkToken(ctx context.Context, token string) (entity.Group, error)
}

// ParticipantRepository é o repositório de participantes.
type ParticipantRepository interface {
	Create(ctx context.Context, participants []entity.Participant) error
	ListPublicByGroup(ctx context.Context, groupID uuid.UUID) ([]entity.PublicParticipant, error)
}
