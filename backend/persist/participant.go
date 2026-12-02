package persist

import (
	"context"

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
