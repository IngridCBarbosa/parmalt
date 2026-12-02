//go:build integration

package usecase_test

import (
	"context"
	"testing"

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

// setupEntities monta o que o caso de uso recebe, como o dto faria.
func setupEntities(t *testing.T, groupName string, participantNames ...string) (entity.Group, []entity.Participant) {
	t.Helper()
	group, err := entity.NewGroup(groupName)
	if err != nil {
		t.Fatalf("new group: %v", err)
	}
	return group, entity.NewParticipants(group, participantNames)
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
