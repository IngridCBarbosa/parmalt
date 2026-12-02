package handler_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/parmalt/backend/entity"
	"github.com/parmalt/backend/handler"
	"github.com/parmalt/backend/usecase"
)

// Os falsos entram no lugar dos repositórios e da transação: os handlers
// rodam com o caso de uso real, mas sem banco e sem container.

// fakeTx roda a função direto: sem banco, não há transação para abrir.
type fakeTx struct{}

func (fakeTx) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

// fakeGroups é o repositório de grupos: guarda o que gravou e devolve o que o
// teste preparou para a busca.
type fakeGroups struct {
	created entity.Group
	stored  bool
	token   string
	found   entity.Group
	err     error
}

func (f *fakeGroups) Create(ctx context.Context, group entity.Group) error {
	f.stored = true
	f.created = group
	return f.err
}

func (f *fakeGroups) FindByLinkToken(ctx context.Context, token string) (entity.Group, error) {
	f.token = token
	if f.err != nil {
		return entity.Group{}, f.err
	}
	return f.found, nil
}

// fakeParticipants é o repositório de participantes.
type fakeParticipants struct {
	created []entity.Participant
	public  []entity.PublicParticipant
	err     error
}

func (f *fakeParticipants) Create(ctx context.Context, participants []entity.Participant) error {
	f.created = participants
	return f.err
}

func (f *fakeParticipants) ListPublicByGroup(ctx context.Context, groupID uuid.UUID) ([]entity.PublicParticipant, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.public, nil
}

// errDatabaseFailure simula um erro interno com detalhe que não pode vazar.
var errDatabaseFailure = errors.New("persist: connection refused: invalid password")

// validBody é o corpo que passa por toda a validação.
const validBody = `{"name":"Natal 2026","participants":["Ana","Bia","Caio"]}`

// setupCreateGroup monta o handler de criação sobre o caso de uso real. O erro
// informado é o que os repositórios devolvem.
func setupCreateGroup(t *testing.T, repoErr error) (http.HandlerFunc, *fakeGroups, *fakeParticipants) {
	t.Helper()
	groups := &fakeGroups{err: repoErr}
	participants := &fakeParticipants{err: repoErr}
	return handler.CreateGroup(usecase.NewCreateGroup(fakeTx{}, groups, participants)), groups, participants
}

// postCreateGroup envia um POST /api/v1/groups com o corpo informado.
func postCreateGroup(t *testing.T, h http.HandlerFunc, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/groups", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}

// setupGetGroup monta o handler da tela de participar sobre o caso de uso real.
func setupGetGroup(t *testing.T, groups *fakeGroups, participants *fakeParticipants) http.HandlerFunc {
	t.Helper()
	return handler.GetGroup(usecase.NewGetGroup(groups, participants))
}

// getGroup envia um GET /api/v1/groups/{token} por um router chi, que é quem
// preenche o parâmetro da rota.
func getGroup(t *testing.T, h http.HandlerFunc, token string) *httptest.ResponseRecorder {
	t.Helper()
	router := chi.NewRouter()
	router.Get("/api/v1/groups/{token}", h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/groups/"+token, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}
