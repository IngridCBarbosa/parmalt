// Package fixtures monta e grava dados de teste no banco.
//
// Escreve com gorm direto, sem passar pelos repositórios, para um bug no
// código sob teste não passar despercebido por estar também na fixture.
package fixtures

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/parmalt/backend/entity"
)

// NewGroup monta um grupo válido, com link_token único por chamada.
func NewGroup(t *testing.T, name string) entity.Group {
	t.Helper()
	return entity.Group{
		ID:        uuid.New(),
		Name:      name,
		LinkToken: uuid.NewString(),
		CreatedAt: time.Now().UTC(),
	}
}

// NewParticipants monta os participantes de um grupo a partir dos nomes.
func NewParticipants(t *testing.T, group entity.Group, names ...string) []entity.Participant {
	t.Helper()
	now := time.Now().UTC()

	participants := make([]entity.Participant, 0, len(names))
	for _, name := range names {
		participants = append(participants, entity.Participant{
			ID:        uuid.New(),
			GroupID:   group.ID,
			Name:      name,
			CreatedAt: now,
		})
	}
	return participants
}

// SeedGroup grava um grupo com os nomes informados e devolve o que foi gravado.
func SeedGroup(t *testing.T, conn *gorm.DB, name string, names ...string) (entity.Group, []entity.Participant) {
	t.Helper()
	ctx := context.Background()

	group := NewGroup(t, name)
	participants := NewParticipants(t, group, names...)

	if err := conn.WithContext(ctx).Create(&group).Error; err != nil {
		t.Fatalf("store group: %v", err)
	}
	// Sem nomes fica só o grupo: é como se arranja um grupo vazio.
	if len(participants) > 0 {
		if err := conn.WithContext(ctx).Create(&participants).Error; err != nil {
			t.Fatalf("store participants: %v", err)
		}
	}
	return group, participants
}

// CountRows conta as linhas de uma tabela que pertencem a um grupo.
func CountRows(t *testing.T, conn *gorm.DB, table string, groupID uuid.UUID) int64 {
	t.Helper()
	var total int64
	err := conn.WithContext(context.Background()).
		Table(table).
		Where("group_id = ?", groupID).
		Count(&total).Error
	if err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return total
}

// MarkDrawn marca que a pessoa já sorteou, como o endpoint de sortear fará:
// friend_id, drawn_at e token_hash são preenchidos juntos — o CHECK
// draw_complete do banco não aceita um sem os outros.
func MarkDrawn(t *testing.T, conn *gorm.DB, participant, friend entity.Participant) {
	t.Helper()

	err := conn.WithContext(context.Background()).
		Model(&entity.Participant{}).
		Where("id = ?", participant.ID).
		Updates(map[string]any{
			"friend_id":  friend.ID,
			"drawn_at":   time.Now().UTC(),
			"token_hash": []byte("fixture-hash"),
		}).Error
	if err != nil {
		t.Fatalf("mark participant %q as drawn: %v", participant.Name, err)
	}
}
