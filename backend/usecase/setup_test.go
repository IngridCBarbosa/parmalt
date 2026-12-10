//go:build integration

package usecase_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/parmalt/backend/db"
	"github.com/parmalt/backend/db/fixtures"
	"github.com/parmalt/backend/entity"
	"github.com/parmalt/backend/persist"
	"github.com/parmalt/backend/usecase"
)

// Arranjo e leitura compartilhados pelos testes deste pacote.

// setupCreateGroup liga o caso de uso aos repositórios reais, na transação
// real: o que muda nos testes é só o que entra na chamada.
func setupCreateGroup(t *testing.T) *usecase.CreateGroup {
	t.Helper()
	return usecase.NewCreateGroup(
		db.NewManager(testDB),
		persist.NewGroupRepository(testDB),
		persist.NewParticipantRepository(testDB),
	)
}

// pointerTo devolve o endereço do valor informado. Os campos opcionais do
// grupo são ponteiros, e literal não tem endereço.
func pointerTo[T any](value T) *T { return &value }

// setupEntities monta o que o caso de uso recebe, como o dto faria.
func setupEntities(t *testing.T, params entity.NewGroupParams, participantNames ...string) (entity.Group, []entity.Participant) {
	t.Helper()
	group, err := entity.NewGroup(params)
	if err != nil {
		t.Fatalf("new group: %v", err)
	}
	return group, entity.NewParticipants(group, participantNames)
}

// setupManyNames devolve a quantidade pedida de nomes diferentes. Serve para
// os casos do mínimo e do teto do grupo.
func setupManyNames(t *testing.T, total int) []string {
	t.Helper()
	names := make([]string, 0, total)
	for i := range total {
		names = append(names, fmt.Sprintf("Pessoa %d", i+1))
	}
	return names
}

// centsOrZero põe o valor sugerido numa forma que dá para comparar: sem
// valor vira 0, que nenhum grupo pode ter gravado.
func centsOrZero(cents *int) int {
	if cents == nil {
		return 0
	}
	return *cents
}

// dayOrEmpty põe o dia da troca numa forma que dá para comparar, sem depender
// do fuso em que o banco devolveu a data. Sem dia marcado vira string vazia.
func dayOrEmpty(date *time.Time) string {
	if date == nil {
		return ""
	}
	return date.Format("2006-01-02")
}

// setupGetGroup liga o caso de uso de leitura aos repositórios reais.
func setupGetGroup(t *testing.T) *usecase.GetGroup {
	t.Helper()
	return usecase.NewGetGroup(
		persist.NewGroupRepository(testDB),
		persist.NewParticipantRepository(testDB),
	)
}

// findGroup busca o grupo gravado e falha se não achar.
func findGroup(t *testing.T, id uuid.UUID) entity.Group {
	t.Helper()
	var stored entity.Group
	if err := testDB.WithContext(context.Background()).First(&stored, "id = ?", id).Error; err != nil {
		t.Fatalf("find stored group: %v", err)
	}
	return stored
}

// countGroups conta as linhas de groups com esse id: 0 ou 1.
func countGroups(t *testing.T, id uuid.UUID) int64 {
	t.Helper()
	var total int64
	err := testDB.WithContext(context.Background()).
		Model(&entity.Group{}).
		Where("id = ?", id).
		Count(&total).Error
	if err != nil {
		t.Fatalf("count groups: %v", err)
	}
	return total
}

// countParticipants conta os participantes gravados de um grupo.
func countParticipants(t *testing.T, groupID uuid.UUID) int64 {
	t.Helper()
	return fixtures.CountRows(t, testDB, "participants", groupID)
}

// setupDrawFriend liga o sorteio aos repositórios reais, na transação real:
// é com a transação de verdade que a trava do grupo vale.
func setupDrawFriend(t *testing.T) *usecase.DrawFriend {
	t.Helper()
	return usecase.NewDrawFriend(
		db.NewManager(testDB),
		persist.NewGroupRepository(testDB),
		persist.NewParticipantRepository(testDB),
	)
}

// setupSeededGroup grava um grupo com seus participantes, pronto para sortear.
func setupSeededGroup(t *testing.T, name string, participantNames ...string) (entity.Group, []entity.Participant) {
	t.Helper()
	return fixtures.SeedGroup(t, testDB, name, participantNames...)
}

// findParticipant busca um participante gravado e falha se não achar.
func findParticipant(t *testing.T, id uuid.UUID) entity.Participant {
	t.Helper()
	var stored entity.Participant
	if err := testDB.WithContext(context.Background()).First(&stored, "id = ?", id).Error; err != nil {
		t.Fatalf("find participant: %v", err)
	}
	return stored
}

// snapshotDraws lê do banco quem do grupo já sorteou. É com ele que se
// confere que uma recusa não mexeu em nada.
func snapshotDraws(t *testing.T, groupID uuid.UUID) map[uuid.UUID]bool {
	t.Helper()

	var stored []entity.Participant
	err := testDB.WithContext(context.Background()).
		Find(&stored, "group_id = ?", groupID).Error
	if err != nil {
		t.Fatalf("snapshot draws: %v", err)
	}

	drawn := make(map[uuid.UUID]bool, len(stored))
	for _, p := range stored {
		drawn[p.ID] = p.HasDrawn()
	}
	return drawn
}

// setupGetResult liga o caso de uso de rever o resultado aos repositórios
// reais.
func setupGetResult(t *testing.T) *usecase.GetResult {
	t.Helper()
	return usecase.NewGetResult(
		persist.NewGroupRepository(testDB),
		persist.NewParticipantRepository(testDB),
	)
}
