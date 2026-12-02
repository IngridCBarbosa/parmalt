package handler_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/parmalt/backend/entity"
	"github.com/parmalt/backend/handler"
	"github.com/parmalt/backend/usecase"
)

// fakeRepo entra no lugar dos repositórios e da transação de verdade: o
// handler roda com o caso de uso real, mas sem banco e sem container.
type fakeRepo struct {
	called       bool
	group        entity.Group
	participants []entity.Participant
	err          error
}

// Do roda a função direto: sem banco, não há transação para abrir.
func (f *fakeRepo) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

// Create guarda o grupo recebido (usecase.GroupWriter).
func (f *fakeRepo) Create(ctx context.Context, group entity.Group) error {
	f.called = true
	f.group = group
	return f.err
}

// CreateParticipants guarda os participantes recebidos.
func (f *fakeRepo) CreateParticipants(ctx context.Context, participants []entity.Participant) error {
	f.participants = participants
	return f.err
}

// participantWriter adapta fakeRepo ao usecase.ParticipantWriter, que também
// declara um método Create — com outra assinatura.
type participantWriter struct{ repo *fakeRepo }

func (p participantWriter) Create(ctx context.Context, participants []entity.Participant) error {
	return p.repo.CreateParticipants(ctx, participants)
}

// errDatabaseFailure simula um erro interno com detalhe que não pode vazar.
var errDatabaseFailure = errors.New("persist: connection refused: invalid password")

// validBody é o corpo que passa por toda a validação.
const validBody = `{"name":"Natal 2026","participants":["Ana","Bia","Caio"]}`

// setupCreateGroup monta o handler sobre o caso de uso real e devolve também
// o repositório falso, para o teste conferir o que chegou lá. O erro informado
// é o que o repositório devolve.
func setupCreateGroup(t *testing.T, repoErr error) (http.HandlerFunc, *fakeRepo) {
	t.Helper()
	repo := &fakeRepo{err: repoErr}
	return handler.CreateGroup(usecase.NewCreateGroup(repo, repo, participantWriter{repo})), repo
}

// postCreateGroup envia um POST /api/v1/groups com o corpo informado.
func postCreateGroup(t *testing.T, h http.HandlerFunc, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/groups", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}
