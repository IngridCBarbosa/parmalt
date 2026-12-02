package handler_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/parmalt/backend/handler/dto"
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
			h, repo := setupCreateGroup(t, tc.repoErr)

			rec := postCreateGroup(t, h, tc.body)

			if rec.Code != tc.wantStatus {
				t.Fatalf("want %d, got %d: %s", tc.wantStatus, rec.Code, rec.Body.String())
			}
			if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
				t.Fatalf("want JSON, got Content-Type %q", got)
			}
			if repo.called != tc.wantStored {
				t.Fatalf("want the repository called=%v, got %v", tc.wantStored, repo.called)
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
			if body.Name != repo.group.Name {
				t.Fatalf("the response says %q and the repository got %q", body.Name, repo.group.Name)
			}
			if len(body.Participants) != len(tc.wantParticipants) {
				t.Fatalf("want %d participants, got %d", len(tc.wantParticipants), len(body.Participants))
			}
			for i, want := range tc.wantParticipants {
				if body.Participants[i].Name != want {
					t.Fatalf("want %q at index %d, got %q", want, i, body.Participants[i].Name)
				}
				if repo.participants[i].Name != want {
					t.Fatalf("the repository got %q at index %d", repo.participants[i].Name, i)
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
