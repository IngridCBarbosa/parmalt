package handler_test

import (
	"context"
	"errors"
	"fmt"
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

func (fakeTx) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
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

// LockByLinkToken responde como a busca normal: sem banco não há trava.
func (f *fakeGroups) LockByLinkToken(ctx context.Context, token string) (entity.Group, error) {
	return f.FindByLinkToken(ctx, token)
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
	// people é a lista interna que o sorteio lê; drawn é o sorteio gravado.
	people []entity.Participant
	drawn  entity.Participant
	saved  bool
	err    error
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

// bodyWithParticipants monta um corpo de criação com a quantidade pedida de
// nomes diferentes. Serve para o caso do teto do grupo.
func bodyWithParticipants(total int) string {
	names := make([]string, 0, total)
	for i := range total {
		names = append(names, fmt.Sprintf(`"Pessoa %d"`, i+1))
	}
	return `{"name":"Grupo grande","participants":[` + strings.Join(names, ",") + `]}`
}

// pointerTo devolve o endereço do valor informado: os campos opcionais da
// resposta são ponteiros, e literal não tem endereço.
func pointerTo[T any](value T) *T { return &value }

// centsOrZero põe o valor sugerido numa forma que dá para comparar: sem
// valor vira 0, que nenhuma resposta pode trazer.
func centsOrZero(cents *int) int {
	if cents == nil {
		return 0
	}
	return *cents
}

// textOrEmpty põe um campo opcional de texto numa forma que dá para comparar.
func textOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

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

// ListByGroup devolve a lista interna que o teste preparou.
func (f *fakeParticipants) ListByGroup(ctx context.Context, groupID uuid.UUID) ([]entity.Participant, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.people, nil
}

// SaveDraw guarda o sorteio recebido, para o teste conferir o que seria gravado.
func (f *fakeParticipants) SaveDraw(ctx context.Context, participant entity.Participant) error {
	f.saved = true
	f.drawn = participant
	return f.err
}

// setupDrawFriend monta o handler do sorteio sobre o caso de uso real, com um
// grupo de três pessoas nos falsos. Quando alreadyDrawn é verdadeiro, a
// primeira pessoa da lista já sorteou.
func setupDrawFriend(t *testing.T, repoErr error, alreadyDrawn bool) (http.HandlerFunc, *fakeGroups, *fakeParticipants) {
	t.Helper()

	group, err := entity.NewGroup(entity.NewGroupParams{Name: "Natal 2026"})
	if err != nil {
		t.Fatalf("new group: %v", err)
	}

	people := entity.NewParticipants(group, []string{"Ana", "Bia", "Caio"})
	if alreadyDrawn {
		if _, err := people[0].Draw(people[1]); err != nil {
			t.Fatalf("mark the first participant as drawn: %v", err)
		}
	}

	groups := &fakeGroups{found: group, err: repoErr}
	participants := &fakeParticipants{people: people, err: repoErr}

	return handler.DrawFriend(usecase.NewDrawFriend(fakeTx{}, groups, participants)), groups, participants
}

// postDraw envia um POST /api/v1/groups/{token}/draw por um router chi, que é
// quem preenche o parâmetro da rota.
func postDraw(t *testing.T, h http.HandlerFunc, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	router := chi.NewRouter()
	router.Post("/api/v1/groups/{token}/draw", h)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/groups/"+token+"/draw", strings.NewReader(body))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// drawBody monta o corpo do sorteio com o id de quem clicou.
func drawBody(id uuid.UUID) string {
	return `{"participant_id":"` + id.String() + `"}`
}

// setupGetResult monta o handler de rever o resultado sobre o caso de uso
// real, com um grupo em que a primeira pessoa já sorteou. Devolve também o
// token do sorteio, que é o que o navegador apresenta.
func setupGetResult(t *testing.T, repoErr error) (http.HandlerFunc, *fakeParticipants, string) {
	t.Helper()

	group, err := entity.NewGroup(entity.NewGroupParams{Name: "Natal 2026"})
	if err != nil {
		t.Fatalf("new group: %v", err)
	}

	people := entity.NewParticipants(group, []string{"Ana", "Bia", "Caio"})
	resultToken, err := people[0].Draw(people[1])
	if err != nil {
		t.Fatalf("draw: %v", err)
	}

	groups := &fakeGroups{found: group, err: repoErr}
	participants := &fakeParticipants{people: people, err: repoErr}

	return handler.GetResult(usecase.NewGetResult(groups, participants)), participants, resultToken
}

// getResult envia um GET /api/v1/groups/{token}/result por um router chi, com
// o token do sorteio no header. Header vazio não é enviado.
func getResult(t *testing.T, h http.HandlerFunc, token, resultToken string) *httptest.ResponseRecorder {
	t.Helper()
	router := chi.NewRouter()
	router.Get("/api/v1/groups/{token}/result", h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/groups/"+token+"/result", nil)
	if resultToken != "" {
		req.Header.Set("X-Result-Token", resultToken)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}
