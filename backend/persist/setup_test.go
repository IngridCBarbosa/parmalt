//go:build integration

package persist_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/parmalt/backend/db"
	"github.com/parmalt/backend/db/fixtures"
	"github.com/parmalt/backend/entity"
	"github.com/parmalt/backend/persist"
)

// Arranjo e leitura compartilhados pelos testes deste pacote, para cada caso
// da tabela ficar só com o que tem de particular.

// pointerTo devolve o endereço do valor informado. Os campos opcionais do
// grupo são ponteiros, e literal não tem endereço.
func pointerTo[T any](value T) *T { return &value }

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

// setupGroups devolve o repositório de grupos ligado ao banco dos testes.
func setupGroups(t *testing.T) *persist.GroupRepository {
	t.Helper()
	return persist.NewGroupRepository(testDB)
}

// setupParticipants devolve o repositório de participantes.
func setupParticipants(t *testing.T) *persist.ParticipantRepository {
	t.Helper()
	return persist.NewParticipantRepository(testDB)
}

// setupTransaction devolve o manager e os dois repositórios que vão dividir a
// mesma transação.
func setupTransaction(t *testing.T) (*db.Manager, *persist.GroupRepository, *persist.ParticipantRepository) {
	t.Helper()
	return db.NewManager(testDB), setupGroups(t), setupParticipants(t)
}

// setupStoredGroup grava só o grupo, para os participantes terem onde entrar.
func setupStoredGroup(t *testing.T, name string) entity.Group {
	t.Helper()
	group := fixtures.NewGroup(t, name)
	if err := setupGroups(t).Create(context.Background(), group); err != nil {
		t.Fatalf("create group: %v", err)
	}
	return group
}

// findGroup busca o grupo gravado e falha se não achar.
func findGroup(t *testing.T, id uuid.UUID) entity.Group {
	t.Helper()
	var stored entity.Group
	if err := testDB.WithContext(context.Background()).First(&stored, "id = ?", id).Error; err != nil {
		t.Fatalf("find group: %v", err)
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

// findParticipants devolve os participantes gravados de um grupo.
func findParticipants(t *testing.T, groupID uuid.UUID) []entity.Participant {
	t.Helper()
	var stored []entity.Participant
	err := testDB.WithContext(context.Background()).
		Find(&stored, "group_id = ?", groupID).Error
	if err != nil {
		t.Fatalf("find participants: %v", err)
	}
	return stored
}

// countParticipants conta os participantes gravados de um grupo.
func countParticipants(t *testing.T, groupID uuid.UUID) int64 {
	t.Helper()
	return fixtures.CountRows(t, testDB, "participants", groupID)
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
