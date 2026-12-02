// Package usecase contém as regras de negócio do amigo secreto.
package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/parmalt/backend/entity"
	"github.com/parmalt/backend/persist"
)

// MinParticipants é o mínimo para o sorteio fazer sentido. Com menos de 3,
// o único par possível é A↔B, que entrega quem tirou quem.
const MinParticipants = 3

// Erros das regras do grupo.
var (
	ErrNameRequired         = errors.New("usecase: the group name is required")
	ErrTooFewParticipants   = fmt.Errorf("usecase: the group needs at least %d participants", MinParticipants)
	ErrParticipantNoName    = errors.New("usecase: participant without a name")
	ErrDuplicateParticipant = errors.New("usecase: duplicate participant name")
	ErrTokenRequired        = errors.New("usecase: the link token is required")
	ErrGroupNotFound        = errors.New("usecase: group not found")
)

// CreateGroup cria um amigo secreto com seus participantes.
type CreateGroup struct {
	tx           UnitOfWork
	groups       GroupRepository
	participants ParticipantRepository
}

// NewCreateGroup constrói o caso de uso com a transação e os repositórios.
func NewCreateGroup(tx UnitOfWork, groups GroupRepository, participants ParticipantRepository) *CreateGroup {
	return &CreateGroup{
		tx:           tx,
		groups:       groups,
		participants: participants,
	}
}

// Create aplica as regras do amigo secreto e, passando por elas, grava o
// grupo com seus participantes. Quem monta os modelos é o entity; quem
// converte o corpo da requisição é o dto.
func (uc *CreateGroup) Create(ctx context.Context, group entity.Group, participants []entity.Participant) error {
	if err := validate(group, participants); err != nil {
		return err
	}
	return uc.save(ctx, group, participants)
}

// validate são as regras da criação: grupo com nome, gente suficiente e
// ninguém repetido nem sem nome.
func validate(group entity.Group, participants []entity.Participant) error {
	if strings.TrimSpace(group.Name) == "" {
		return ErrNameRequired
	}
	if len(participants) < MinParticipants {
		return ErrTooFewParticipants
	}

	seen := make(map[string]struct{}, len(participants))
	for _, p := range participants {
		name := strings.TrimSpace(p.Name)
		if name == "" {
			return ErrParticipantNoName
		}

		// Minúsculas porque é assim que o índice do banco compara.
		key := strings.ToLower(name)
		if _, repeated := seen[key]; repeated {
			return ErrDuplicateParticipant
		}
		seen[key] = struct{}{}
	}

	return nil
}

// save grava o grupo e os participantes na mesma transação: ou o amigo
// secreto inteiro entra no banco, ou nada entra.
func (uc *CreateGroup) save(ctx context.Context, group entity.Group, participants []entity.Participant) error {
	err := uc.tx.Do(ctx, func(ctx context.Context) error {
		if err := uc.groups.Create(ctx, group); err != nil {
			return err
		}
		return uc.participants.Create(ctx, participants)
	})

	// O índice do banco é a última linha de defesa contra nomes repetidos;
	// a validação acima já pega o caso normal.
	if errors.Is(err, persist.ErrDuplicateParticipantName) {
		return ErrDuplicateParticipant
	}
	return err
}

// GetGroup abre um amigo secreto a partir do link de participar.
type GetGroup struct {
	groups       GroupRepository
	participants ParticipantRepository
}

// NewGetGroup constrói o caso de uso com os repositórios.
func NewGetGroup(groups GroupRepository, participants ParticipantRepository) *GetGroup {
	return &GetGroup{groups: groups, participants: participants}
}

// ByLinkToken devolve o grupo do link e sua lista pública de participantes.
// O link_token é a única chave: o id do grupo não abre nada.
func (uc *GetGroup) ByLinkToken(ctx context.Context, token string) (entity.Group, []entity.PublicParticipant, error) {
	if strings.TrimSpace(token) == "" {
		return entity.Group{}, nil, ErrTokenRequired
	}

	group, err := uc.groups.FindByLinkToken(ctx, token)
	if err != nil {
		if errors.Is(err, persist.ErrGroupNotFound) {
			return entity.Group{}, nil, ErrGroupNotFound
		}
		return entity.Group{}, nil, err
	}

	participants, err := uc.participants.ListPublicByGroup(ctx, group.ID)
	if err != nil {
		return entity.Group{}, nil, err
	}

	return group, participants, nil
}
