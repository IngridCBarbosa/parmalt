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
	"github.com/parmalt/backend/usecase"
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
		// o combinado esperado na resposta: nulo e vazio são grupo sem valor
		// e sem dia marcado.
		wantValueCents   *int
		wantExchangeDate string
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
			name:             "Should create the group with the suggested value and the exchange date",
			body:             `{"name":"Natal 2026","participants":["Ana","Bia","Caio"],"suggested_value_cents":5000,"exchange_date":"2026-12-24"}`,
			wantStatus:       http.StatusCreated,
			wantStored:       true,
			wantParticipants: []string{"Ana", "Bia", "Caio"},
			wantValueCents:   pointerTo(5000),
			wantExchangeDate: "2026-12-24",
		},
		{
			name:        "Should return 400 when the suggested value is zero",
			body:        `{"name":"Natal 2026","participants":["Ana","Bia","Caio"],"suggested_value_cents":0}`,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "the suggested value must be greater than zero",
		},
		{
			name:        "Should return 400 when the exchange date is in another format",
			body:        `{"name":"Natal 2026","participants":["Ana","Bia","Caio"],"exchange_date":"24/12/2026"}`,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "YYYY-MM-DD",
		},
		{
			name:        "Should return 400 when there are more participants than the maximum",
			body:        bodyWithParticipants(usecase.MaxParticipants + 1),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "at most 30 participants",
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
			if got, want := centsOrZero(body.SuggestedValueCents), centsOrZero(tc.wantValueCents); got != want {
				t.Fatalf("want suggested value %d in the response, got %d", want, got)
			}
			if got := textOrEmpty(body.ExchangeDate); got != tc.wantExchangeDate {
				t.Fatalf("want exchange date %q in the response, got %q", tc.wantExchangeDate, got)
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

			group, err := entity.NewGroup(entity.NewGroupParams{Name: "Natal 2026"})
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

// TestDrawFriend roda os casos do clique em sortear: quem clica, o status que
// sai e o que teria sido gravado.
func TestDrawFriend(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// body monta o corpo a partir da lista que os falsos devolvem: é
		// onde cada caso escolhe quem clicou em sortear.
		body func(people []entity.Participant) string
		// repoErr é o erro que os repositórios devolvem.
		repoErr error
		// alreadyDrawn marca a primeira pessoa da lista como já sorteada.
		alreadyDrawn bool
		wantStatus   int
		// wantMessage é o trecho esperado em {"error": ...}; vazio é sucesso.
		wantMessage string
		// wantSaved diz se o sorteio tinha que ter sido gravado.
		wantSaved bool
	}{
		{
			name:       "Should draw a friend and return the result token",
			body:       func(people []entity.Participant) string { return drawBody(people[0].ID) },
			wantStatus: http.StatusOK,
			wantSaved:  true,
		},
		{
			name:        "Should return 400 when the body is not JSON",
			body:        func([]entity.Participant) string { return `{"participant_id":` },
			wantStatus:  http.StatusBadRequest,
			wantMessage: "invalid request body",
		},
		{
			name:        "Should return 400 when the participant id is missing",
			body:        func([]entity.Participant) string { return `{}` },
			wantStatus:  http.StatusBadRequest,
			wantMessage: "the participant id is required",
		},
		{
			name:        "Should return 404 when the link does not exist",
			body:        func(people []entity.Participant) string { return drawBody(people[0].ID) },
			repoErr:     persist.ErrGroupNotFound,
			wantStatus:  http.StatusNotFound,
			wantMessage: "group not found",
		},
		{
			// Id de participante de outro grupo não vale nesse link.
			name:        "Should return 404 when the participant is not in the group",
			body:        func([]entity.Participant) string { return drawBody(uuid.New()) },
			wantStatus:  http.StatusNotFound,
			wantMessage: "participant not found in this group",
		},
		{
			name:         "Should return 409 when the participant has already drawn",
			body:         func(people []entity.Participant) string { return drawBody(people[0].ID) },
			alreadyDrawn: true,
			wantStatus:   http.StatusConflict,
			wantMessage:  "this participant has already drawn",
		},
		{
			name:        "Should return 500 without internal detail when the repository fails",
			body:        func(people []entity.Participant) string { return drawBody(people[0].ID) },
			repoErr:     errDatabaseFailure,
			wantStatus:  http.StatusInternalServerError,
			wantMessage: "could not draw a friend",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h, groups, participants := setupDrawFriend(t, tc.repoErr, tc.alreadyDrawn)

			rec := postDraw(t, h, "um-token-qualquer", tc.body(participants.people))

			if rec.Code != tc.wantStatus {
				t.Fatalf("want %d, got %d: %s", tc.wantStatus, rec.Code, rec.Body.String())
			}
			if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
				t.Fatalf("want JSON, got Content-Type %q", got)
			}
			if participants.saved != tc.wantSaved {
				t.Fatalf("want the draw stored=%v, got %v", tc.wantSaved, participants.saved)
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

			var body dto.DrawResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("response is not valid JSON: %v", err)
			}
			if groups.token != "um-token-qualquer" {
				t.Fatalf("the repository got the token %q", groups.token)
			}

			drawer := participants.people[0]
			if body.Friend.ID == drawer.ID {
				t.Fatalf("the participant drew themselves: %s", rec.Body.String())
			}
			if body.Friend.Name == "" || body.ResultToken == "" {
				t.Fatalf("the response came without the friend or the token: %s", rec.Body.String())
			}

			// O que iria para o banco tem de bater com o que saiu na resposta.
			stored := participants.drawn
			if stored.ID != drawer.ID {
				t.Fatalf("the draw was stored for %q, want %q", stored.Name, drawer.Name)
			}
			if stored.FriendID == nil || *stored.FriendID != body.Friend.ID {
				t.Fatalf("stored friend %v differs from the response %v", stored.FriendID, body.Friend.ID)
			}
			if stored.DrawnAt == nil || len(stored.TokenHash) == 0 {
				t.Fatalf("the draw was stored without drawn_at or token_hash: %+v", stored)
			}
			// O token em claro não pode ir para o banco: lá fica só o hash.
			if strings.Contains(string(stored.TokenHash), body.ResultToken) {
				t.Fatalf("the plain token was stored instead of its hash")
			}

			// Só o amigo sai aqui: nem o token guardado, nem a lista do grupo.
			for _, forbidden := range []string{"token_hash", "friend_id", "drawn_at", "link_token", "participants"} {
				if strings.Contains(rec.Body.String(), forbidden) {
					t.Fatalf("the response exposed %q: %s", forbidden, rec.Body.String())
				}
			}
		})
	}
}

// TestGetResult roda os casos de rever o resultado: o token do sorteio vem no
// header, e sem ele a resposta não conta nada.
func TestGetResult(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// resultToken devolve o que vai no header, a partir do token do
		// sorteio que o arranjo fez; vazio é não mandar o header.
		resultToken func(drawn string) string
		// repoErr é o erro que os repositórios devolvem.
		repoErr    error
		wantStatus int
		// wantMessage é o trecho esperado em {"error": ...}; vazio é sucesso.
		wantMessage string
	}{
		{
			name:        "Should show the draw again to whoever has the token",
			resultToken: func(drawn string) string { return drawn },
			wantStatus:  http.StatusOK,
		},
		{
			name:        "Should return 400 without the result token header",
			resultToken: func(string) string { return "" },
			wantStatus:  http.StatusBadRequest,
			wantMessage: "the result token is required",
		},
		{
			name:        "Should return 404 for a token that matches nobody",
			resultToken: func(string) string { return "RW54jtfPCGwcT0xNcg1mSS4cVOTgqESXYo8-7Fn8ZTk" },
			wantStatus:  http.StatusNotFound,
			wantMessage: "result not found",
		},
		{
			name:        "Should return 404 when the link does not exist",
			resultToken: func(drawn string) string { return drawn },
			repoErr:     persist.ErrGroupNotFound,
			wantStatus:  http.StatusNotFound,
			wantMessage: "group not found",
		},
		{
			name:        "Should return 500 without internal detail when the repository fails",
			resultToken: func(drawn string) string { return drawn },
			repoErr:     errDatabaseFailure,
			wantStatus:  http.StatusInternalServerError,
			wantMessage: "could not load the result",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h, participants, drawn := setupGetResult(t, tc.repoErr)

			rec := getResult(t, h, "um-token-qualquer", tc.resultToken(drawn))

			if rec.Code != tc.wantStatus {
				t.Fatalf("want %d, got %d: %s", tc.wantStatus, rec.Code, rec.Body.String())
			}
			if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
				t.Fatalf("want JSON, got Content-Type %q", got)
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
				// A recusa não pode entregar nome nenhum do grupo.
				for _, p := range participants.people {
					if strings.Contains(rec.Body.String(), p.Name) {
						t.Fatalf("the refusal exposed %q: %s", p.Name, rec.Body.String())
					}
				}
				return
			}

			var body dto.ResultResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("response is not valid JSON: %v", err)
			}

			drawer, friend := participants.people[0], participants.people[1]
			if body.Participant.ID != drawer.ID || body.Participant.Name != drawer.Name {
				t.Fatalf("want the draw of %q, got %+v", drawer.Name, body.Participant)
			}
			if body.Friend.ID != friend.ID || body.Friend.Name != friend.Name {
				t.Fatalf("want the friend %q, got %+v", friend.Name, body.Friend)
			}

			// Mostra o par e nada mais: nem o token guardado, nem quem sobrou.
			for _, forbidden := range []string{"token_hash", "friend_id", "drawn_at", "link_token", "result_token", drawn, participants.people[2].Name} {
				if strings.Contains(rec.Body.String(), forbidden) {
					t.Fatalf("the response exposed %q: %s", forbidden, rec.Body.String())
				}
			}
		})
	}
}
