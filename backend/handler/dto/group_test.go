package dto_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/parmalt/backend/entity"
	"github.com/parmalt/backend/handler/dto"
)

// pointerTo devolve o endereço do valor informado. Os campos opcionais do
// corpo da requisição são ponteiros, e literal não tem endereço.
func pointerTo[T any](value T) *T { return &value }

// TestToEntities confere a conversão do corpo da requisição em entidades: o
// que o dto faz é aparar espaços e ler a data; recusar nome é do usecase.
func TestToEntities(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name                 string
		request              dto.CreateGroupRequest
		wantGroupName        string
		wantParticipantNames []string
		// wantValueCents é o valor sugerido esperado; nulo é valor livre.
		wantValueCents *int
		// wantExchangeDate é o dia esperado em YYYY-MM-DD; vazio é sem data.
		wantExchangeDate string
		// wantErr é o erro de formato esperado; vazio é conversão que passa.
		wantErr error
	}{
		{
			name: "Should read the suggested value and the exchange date",
			request: dto.CreateGroupRequest{
				Name:                "Natal 2026",
				Participants:        []string{"Ana", "Bia", "Caio"},
				SuggestedValueCents: pointerTo(5000),
				ExchangeDate:        pointerTo("2026-12-24"),
			},
			wantGroupName:        "Natal 2026",
			wantParticipantNames: []string{"Ana", "Bia", "Caio"},
			wantValueCents:       pointerTo(5000),
			wantExchangeDate:     "2026-12-24",
		},
		{
			// O "Livre" da tela e o grupo sem dia marcado chegam assim.
			name: "Should accept a group without value and without date",
			request: dto.CreateGroupRequest{
				Name:         "Sem combinado",
				Participants: []string{"Ana", "Bia", "Caio"},
			},
			wantGroupName:        "Sem combinado",
			wantParticipantNames: []string{"Ana", "Bia", "Caio"},
		},
		{
			name: "Should treat a blank exchange date as no date",
			request: dto.CreateGroupRequest{
				Name:         "Data em branco",
				Participants: []string{"Ana", "Bia", "Caio"},
				ExchangeDate: pointerTo("   "),
			},
			wantGroupName:        "Data em branco",
			wantParticipantNames: []string{"Ana", "Bia", "Caio"},
		},
		{
			name: "Should reject an exchange date in another format",
			request: dto.CreateGroupRequest{
				Name:         "Data brasileira",
				ExchangeDate: pointerTo("24/12/2026"),
			},
			wantErr: dto.ErrInvalidExchangeDate,
		},
		{
			name: "Should reject a day that does not exist",
			request: dto.CreateGroupRequest{
				Name:         "Fevereiro comprido",
				ExchangeDate: pointerTo("2026-02-31"),
			},
			wantErr: dto.ErrInvalidExchangeDate,
		},
		{
			name: "Should trim the spaces around the names",
			request: dto.CreateGroupRequest{
				Name:         "   Amigo secreto do trabalho   ",
				Participants: []string{"  Ana  ", "Bia\t", " Caio"},
			},
			wantGroupName:        "Amigo secreto do trabalho",
			wantParticipantNames: []string{"Ana", "Bia", "Caio"},
		},
		{
			name: "Should keep a name left blank by the trim",
			request: dto.CreateGroupRequest{
				Name:         "Com nome vazio",
				Participants: []string{"Ana", "   ", "Caio"},
			},
			wantGroupName:        "Com nome vazio",
			wantParticipantNames: []string{"Ana", "", "Caio"},
		},
		{
			name: "Should build an empty list without participants",
			request: dto.CreateGroupRequest{
				Name: "Sozinho",
			},
			wantGroupName:        "Sozinho",
			wantParticipantNames: []string{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			group, participants, err := tc.request.ToEntities()

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("want %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("to entities: %v", err)
			}

			if tc.wantValueCents == nil && group.SuggestedValueCents != nil {
				t.Fatalf("want no suggested value, got %d", *group.SuggestedValueCents)
			}
			if tc.wantValueCents != nil {
				if group.SuggestedValueCents == nil {
					t.Fatalf("want suggested value %d, got none", *tc.wantValueCents)
				}
				if *group.SuggestedValueCents != *tc.wantValueCents {
					t.Fatalf("want suggested value %d, got %d", *tc.wantValueCents, *group.SuggestedValueCents)
				}
			}

			gotDate := ""
			if group.ExchangeDate != nil {
				gotDate = group.ExchangeDate.Format("2006-01-02")
			}
			if gotDate != tc.wantExchangeDate {
				t.Fatalf("want exchange date %q, got %q", tc.wantExchangeDate, gotDate)
			}

			if group.Name != tc.wantGroupName {
				t.Fatalf("want group name %q, got %q", tc.wantGroupName, group.Name)
			}
			if group.ID == uuid.Nil || group.LinkToken == "" {
				t.Fatal("want the group with an id and a link_token")
			}
			if len(participants) != len(tc.wantParticipantNames) {
				t.Fatalf("want %d participants, got %d", len(tc.wantParticipantNames), len(participants))
			}
			for i, want := range tc.wantParticipantNames {
				if participants[i].Name != want {
					t.Fatalf("want %q at index %d, got %q", want, i, participants[i].Name)
				}
				if participants[i].GroupID != group.ID {
					t.Fatalf("participant %q ended up in another group", participants[i].Name)
				}
			}
		})
	}
}

// A resposta da criação devolve o combinado do presente e não pode entregar
// quem tirou quem, nem que o sorteio já tenha acontecido nas entidades.
func TestNewCreateGroupResponse(t *testing.T) {
	t.Parallel()

	group, err := entity.NewGroup(entity.NewGroupParams{
		Name:                "Natal 2026",
		SuggestedValueCents: pointerTo(5000),
		ExchangeDate:        pointerTo(time.Date(2026, time.December, 24, 0, 0, 0, 0, time.UTC)),
	})
	if err != nil {
		t.Fatalf("new group: %v", err)
	}
	participants := entity.NewParticipants(group, []string{"Ana", "Bia", "Caio"})

	// Simula o depois do sorteio: nada disso pode aparecer na resposta.
	drawnAt := time.Now().UTC()
	participants[0].FriendID = &participants[1].ID
	participants[0].DrawnAt = &drawnAt
	participants[0].TokenHash = []byte("hash")

	response := dto.NewCreateGroupResponse(group, participants)

	if response.ID != group.ID || response.LinkToken != group.LinkToken {
		t.Fatal("the response did not copy the group id and link_token")
	}
	if response.SuggestedValueCents == nil || *response.SuggestedValueCents != 5000 {
		t.Fatalf("want the suggested value in cents, got %v", response.SuggestedValueCents)
	}
	if response.ExchangeDate == nil || *response.ExchangeDate != "2026-12-24" {
		t.Fatalf("want the exchange date as YYYY-MM-DD, got %v", response.ExchangeDate)
	}
	if len(response.Participants) != 3 {
		t.Fatalf("want 3 participants, got %d", len(response.Participants))
	}
	if response.Participants[0].Name != "Ana" {
		t.Fatalf("want Ana first, got %q", response.Participants[0].Name)
	}

	body, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	for _, forbidden := range []string{"friend_id", "friend", "token_hash", "drawn_at", "hash"} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("the response exposed %q: %s", forbidden, body)
		}
	}
}

// A tela de participar vê nome e se a pessoa já sorteou — nada do sorteio em
// si, nem o id e o link_token do grupo, que quem abriu a tela já tem.
func TestNewGroupResponse(t *testing.T) {
	t.Parallel()

	group, err := entity.NewGroup(entity.NewGroupParams{
		Name:                "Natal 2026",
		SuggestedValueCents: pointerTo(3000),
		ExchangeDate:        pointerTo(time.Date(2026, time.December, 20, 0, 0, 0, 0, time.UTC)),
	})
	if err != nil {
		t.Fatalf("new group: %v", err)
	}

	public := []entity.PublicParticipant{
		{ID: uuid.New(), GroupID: group.ID, Name: "Ana", HasDrawn: true},
		{ID: uuid.New(), GroupID: group.ID, Name: "Bia", HasDrawn: false},
	}

	response := dto.NewGroupResponse(group, public)

	if response.Name != "Natal 2026" {
		t.Fatalf("want name %q, got %q", "Natal 2026", response.Name)
	}
	// A tela de participar e a do resultado mostram o combinado: ele tem de
	// vir no mesmo lugar em que o grupo vem.
	if response.SuggestedValueCents == nil || *response.SuggestedValueCents != 3000 {
		t.Fatalf("want the suggested value in cents, got %v", response.SuggestedValueCents)
	}
	if response.ExchangeDate == nil || *response.ExchangeDate != "2026-12-20" {
		t.Fatalf("want the exchange date as YYYY-MM-DD, got %v", response.ExchangeDate)
	}
	if len(response.Participants) != 2 {
		t.Fatalf("want 2 participants, got %d", len(response.Participants))
	}
	if !response.Participants[0].HasDrawn || response.Participants[1].HasDrawn {
		t.Fatalf("has_drawn did not come from the view: %+v", response.Participants)
	}
	if response.Participants[0].ID != public[0].ID {
		t.Fatal("the response did not copy the participant id")
	}

	body, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	for _, forbidden := range []string{"friend_id", "friend", "token_hash", "drawn_at", "link_token", group.ID.String()} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("the response exposed %q: %s", forbidden, body)
		}
	}
}

// TestNewDrawResponse confere a resposta do sorteio: o amigo tirado, o token
// de rever o resultado e nada além disso.
func TestNewDrawResponse(t *testing.T) {
	t.Parallel()

	group, err := entity.NewGroup(entity.NewGroupParams{Name: "Natal 2026"})
	if err != nil {
		t.Fatalf("new group: %v", err)
	}

	people := entity.NewParticipants(group, []string{"Ana", "Bia"})
	drawer, friend := people[0], people[1]

	token, err := drawer.Draw(friend)
	if err != nil {
		t.Fatalf("draw: %v", err)
	}

	response := dto.NewDrawResponse(friend, token)

	if response.Friend.ID != friend.ID || response.Friend.Name != friend.Name {
		t.Fatalf("want the friend %q, got %+v", friend.Name, response.Friend)
	}
	if response.ResultToken != token {
		t.Fatalf("want the token %q, got %q", token, response.ResultToken)
	}

	body, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	// Quem sorteou não aparece, nem o hash guardado, nem o grupo.
	for _, forbidden := range []string{
		"token_hash", "friend_id", "drawn_at", "link_token",
		drawer.ID.String(), drawer.Name, group.ID.String(),
	} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("the response exposed %q: %s", forbidden, body)
		}
	}
}

// TestNewResultResponse confere a resposta de rever o resultado: o par e nada
// além dele — nem o token guardado, nem o horário do sorteio.
func TestNewResultResponse(t *testing.T) {
	t.Parallel()

	group, err := entity.NewGroup(entity.NewGroupParams{Name: "Natal 2026"})
	if err != nil {
		t.Fatalf("new group: %v", err)
	}

	people := entity.NewParticipants(group, []string{"Ana", "Bia"})
	drawer, friend := people[0], people[1]

	resultToken, err := drawer.Draw(friend)
	if err != nil {
		t.Fatalf("draw: %v", err)
	}

	response := dto.NewResultResponse(drawer, friend)

	if response.Participant.ID != drawer.ID || response.Participant.Name != drawer.Name {
		t.Fatalf("want the drawer %q, got %+v", drawer.Name, response.Participant)
	}
	if response.Friend.ID != friend.ID || response.Friend.Name != friend.Name {
		t.Fatalf("want the friend %q, got %+v", friend.Name, response.Friend)
	}

	body, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	for _, forbidden := range []string{"token_hash", "friend_id", "drawn_at", "link_token", resultToken, group.ID.String()} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("the response exposed %q: %s", forbidden, body)
		}
	}
}
