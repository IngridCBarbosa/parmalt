package persist

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/parmalt/backend/entity"
)

// ParticipantRepository guarda participantes.
type ParticipantRepository struct {
	repository
}

// NewParticipantRepository constrói o repositório de participantes.
func NewParticipantRepository(conn *gorm.DB) *ParticipantRepository {
	return &ParticipantRepository{repository{handle: conn}}
}

// Create insere os participantes de uma vez. Dentro de db.Manager.Do, entra
// na transação em curso — é assim que o grupo e os participantes entram
// juntos, ou não entram.
func (r *ParticipantRepository) Create(ctx context.Context, participants []entity.Participant) error {
	if len(participants) == 0 {
		return ErrNoParticipants
	}

	err := r.conn(ctx).Create(&participants).Error
	return translateError("create participants", err)
}

// ListPublicByGroup lê a view public_participants, em ordem de nome: é tudo
// que a tela de participar pode ver. Quem tirou quem não sai por aqui.
func (r *ParticipantRepository) ListPublicByGroup(ctx context.Context, groupID uuid.UUID) ([]entity.PublicParticipant, error) {
	var participants []entity.PublicParticipant

	err := r.conn(ctx).
		Where("group_id = ?", groupID).
		Order("name").
		Find(&participants).Error
	if err != nil {
		return nil, translateError("list public participants", err)
	}

	return participants, nil
}
