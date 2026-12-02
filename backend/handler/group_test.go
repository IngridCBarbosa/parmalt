package handler_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/parmalt/backend/entity"
	"github.com/parmalt/backend/handler/dto"
	"github.com/parmalt/backend/persist"
)

// TestCreateGroup roda todos os casos do endpoint na mesma tabela: o que
// entra no corpo, o status que sai e o que o repositório recebeu.
func TestCreateGroup(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		body string
		// repoErr é o erro que o repositório devolve, para forçar o 500.
		repoErr    error
		wantStatus int
		// wantMessage é o trecho esperado em {"error": ...}; vazio é sucesso.
		wantMessage string
		// wantStored diz se o repositório tinha que ter sido chamado.
		wantStored bool
		// participantes esperados na resposta, quando dá certo.
		wantParticipants []string
	}{
		{
			name:             "Should create the group and return 201",
			body:             validBody,
			wantStatus:       http.StatusCreated,
			wantStored:       true,
			wantParticipants: []string{"Ana", "Bia", "Caio"},
		},
		{
			// O trim é do dto, mas o caminho inteiro tem de chegar aparado
			// no repositório.
			name:             "Should trim the spaces around the names",
			body:             `{"name":"  Natal 2026  ","participants":["  Ana  ","Bia  "," Caio"]}`,
			wantStatus:       http.StatusCreated,
			wantStored:       true,
			wantParticipants: []string{"Ana", "Bia", "Caio"},
		},
		{
			name:        "Should return 400 when the body is not JSON",
			body:        `{"name":`,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "invalid request body",
		},
		{
			name:        "Should return 400 when the group name is blank",
			body:        `{"name":"   ","participants":["Ana","Bia","Caio"]}`,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "the group name is required",
		},
		{
			name:        "Should return 400 when there are fewer than three participants",
			body:        `{"name":"Dupla","participants":["Ana","Bia"]}`,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "at least 3 participants",
		},
		{
			name:        "Should return 400 when a participant has no name",
			body:        `{"name":"x","participants":["Ana","  ","Caio"]}`,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "a participant has no name",
		},
		{
			name:        "Should return 400 when a participant name repeats",
			body:        `{"name":"x","participants":["Ana","ANA","Caio"]}`,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "duplicate participant name",
		},
		{
			// Erro inesperado vira 500 com mensagem genérica: nada de
			// detalhe interno na resposta.
			name:        "Should return 500 without internal detail when the repository fails",
			body:        validBody,
			repoErr:     errDatabaseFailure,
			wantStatus:  http.StatusInternalServerError,
			wantMessage: "could not create the group",
			wantStored:  true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h, groups, participants := setupCreateGroup(t, tc.repoErr)

			rec := postCreateGroup(t, h, tc.body)

			if rec.Code != tc.wantStatus {
				t.Fatalf("want %d, got %d: %s", tc.wantStatus, rec.Code, rec.Body.String())
			}
			if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
				t.Fatalf("want JSON, got Content-Type %q", got)
			}
			if groups.stored != tc.wantStored {
				t.Fatalf("want the repository called=%v, got %v", tc.wantStored, groups.stored)
			}
			if strings.Contains(rec.Body.String(), "password") {
				t.Fatalf("the response leaked the internal error: %s", rec.Body.String())
			}

			if tc.wantMessage != "" {
				var body dto.Error
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("response is not valid JSON: %v", err)
				}
				if !strings.Contains(body.Message, tc.wantMessage) {
					t.Fatalf("want a message containing %q, got %q", tc.wantMessage, body.Message)
				}
				return
			}

			var body dto.CreateGroupResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("response is not valid JSON: %v", err)
			}
			if body.ID == uuid.Nil || body.LinkToken == "" {
				t.Fatalf("the response came without id or link_token: %s", rec.Body.String())
			}
			if body.Name != groups.created.Name {
				t.Fatalf("the response says %q and the repository got %q", body.Name, groups.created.Name)
			}
			if len(body.Participants) != len(tc.wantParticipants) {
				t.Fatalf("want %d participants, got %d", len(tc.wantParticipants), len(body.Participants))
			}
			for i, want := range tc.wantParticipants {
				if body.Participants[i].Name != want {
					t.Fatalf("want %q at index %d, got %q", want, i, body.Participants[i].Name)
				}
				if participants.created[i].Name != want {
					t.Fatalf("the repository got %q at index %d", participants.created[i].Name, i)
				}
			}
			// A criação não pode entregar quem tirou quem — nem campo nulo.
			for _, forbidden := range []string{"friend_id", "friend", "token_hash", "drawn_at"} {
				if strings.Contains(rec.Body.String(), forbidden) {
					t.Fatalf("the response exposed %q: %s", forbidden, rec.Body.String())
				}
			}
		})
	}
}

// TestGetGroup roda os casos do endpoint da tela de participar: o token que
// entra na URL, o status que sai e o que a resposta mostra.
func TestGetGroup(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		token string
		// repoErr é o erro que o repositório devolve.
		repoErr    error
		wantStatus int
		// wantMessage é o trecho esperado em {"error": ...}; vazio é sucesso.
		wantMessage string
		// validateFn confere a resposta, quando dá certo.
		validateFn func(t *testing.T, body dto.GroupResponse)
	}{
		{
			name:       "Should return the group with its participants",
			token:      "um-token-qualquer",
			wantStatus: http.StatusOK,
			validateFn: func(t *testing.T, body dto.GroupResponse) {
				if body.Name != "Natal 2026" {
					t.Fatalf("want name %q, got %q", "Natal 2026", body.Name)
				}
				if len(body.Participants) != 2 {
					t.Fatalf("want 2 participants, got %d", len(body.Participants))
				}
				if body.Participants[0].Name != "Ana" || !body.Participants[0].HasDrawn {
					t.Fatalf("want Ana already drawn, got %+v", body.Participants[0])
				}
				if body.Participants[1].HasDrawn {
					t.Fatalf("want Bia not drawn, got %+v", body.Participants[1])
				}
			},
		},
		{
			name:        "Should return 404 for an unknown token",
			token:       "nao-existe-esse-token",
			repoErr:     persist.ErrGroupNotFound,
			wantStatus:  http.StatusNotFound,
			wantMessage: "group not found",
		},
		{
			name:        "Should return 500 without internal detail when the repository fails",
			token:       "um-token-qualquer",
			repoErr:     errDatabaseFailure,
			wantStatus:  http.StatusInternalServerError,
			wantMessage: "could not load the group",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			group, err := entity.NewGroup("Natal 2026")
			if err != nil {
				t.Fatalf("new group: %v", err)
			}
			groups := &fakeGroups{found: group, err: tc.repoErr}
			participants := &fakeParticipants{
				public: []entity.PublicParticipant{
					{ID: uuid.New(), GroupID: group.ID, Name: "Ana", HasDrawn: true},
					{ID: uuid.New(), GroupID: group.ID, Name: "Bia", HasDrawn: false},
				},
			}

			rec := getGroup(t, setupGetGroup(t, groups, participants), tc.token)

			if rec.Code != tc.wantStatus {
				t.Fatalf("want %d, got %d: %s", tc.wantStatus, rec.Code, rec.Body.String())
			}
			if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
				t.Fatalf("want JSON, got Content-Type %q", got)
			}
			if groups.token != tc.token {
				t.Fatalf("the repository got the token %q, want %q", groups.token, tc.token)
			}
			if strings.Contains(rec.Body.String(), "password") {
				t.Fatalf("the response leaked the internal error: %s", rec.Body.String())
			}

			if tc.wantMessage != "" {
				var body dto.Error
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("response is not valid JSON: %v", err)
				}
				if !strings.Contains(body.Message, tc.wantMessage) {
					t.Fatalf("want a message containing %q, got %q", tc.wantMessage, body.Message)
				}
				return
			}

			var body dto.GroupResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("response is not valid JSON: %v", err)
			}
			tc.validateFn(t, body)

			// Nem a tela de participar pode saber quem tirou quem.
			for _, forbidden := range []string{"friend_id", "friend", "token_hash", "drawn_at", "link_token"} {
				if strings.Contains(rec.Body.String(), forbidden) {
					t.Fatalf("the response exposed %q: %s", forbidden, rec.Body.String())
				}
			}
		})
	}
}
