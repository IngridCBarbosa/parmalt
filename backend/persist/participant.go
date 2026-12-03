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

// Create insere os participantes de uma vez. Dentro de
// db.Manager.WithTransaction, entra na transação em curso — é assim que o
// grupo e os participantes entram juntos, ou não entram.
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

// ListByGroup lê os participantes do grupo como eles estão no banco, com
// friend_id incluído: é a visão interna de que o sorteio precisa para saber
// quem já foi tirado. Nunca deve sair numa resposta — para a tela de
// participar existe ListPublicByGroup.
func (r *ParticipantRepository) ListByGroup(ctx context.Context, groupID uuid.UUID) ([]entity.Participant, error) {
	var participants []entity.Participant

	err := r.conn(ctx).
		Where("group_id = ?", groupID).
		Order("name").
		Find(&participants).Error
	if err != nil {
		return nil, translateError("list participants", err)
	}

	return participants, nil
}

// SaveDraw grava o sorteio de uma pessoa: friend_id, drawn_at e token_hash
// numa tacada, como o CHECK draw_complete exige.
//
// O "friend_id IS NULL" no WHERE é a última linha de defesa contra sortear
// duas vezes: se outra transação já gravou o sorteio dessa pessoa, nenhuma
// linha é tocada e sai ErrAlreadyDrawn.
func (r *ParticipantRepository) SaveDraw(ctx context.Context, participant entity.Participant) error {
	if !participant.HasDrawn() {
		return ErrIncompleteDraw
	}

	result := r.conn(ctx).
		Model(&entity.Participant{}).
		Where("id = ? AND friend_id IS NULL", participant.ID).
		Updates(map[string]any{
			"friend_id":  participant.FriendID,
			"drawn_at":   participant.DrawnAt,
			"token_hash": participant.TokenHash,
		})
	if result.Error != nil {
		return translateError("save draw", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrAlreadyDrawn
	}

	return nil
}
