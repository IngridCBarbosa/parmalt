package dto_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/parmalt/backend/entity"
	"github.com/parmalt/backend/handler/dto"
)

// TestToEntities confere a conversão do corpo da requisição em entidades: o
// que o dto faz é aparar espaços; recusar nome é do usecase.
func TestToEntities(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name                 string
		request              dto.CreateGroupRequest
		wantGroupName        string
		wantParticipantNames []string
	}{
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
			if err != nil {
				t.Fatalf("to entities: %v", err)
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

// A resposta da criação não pode entregar quem tirou quem, nem que o sorteio
// já tenha acontecido nas entidades.
func TestNewCreateGroupResponse(t *testing.T) {
	t.Parallel()

	group, err := entity.NewGroup("Natal 2026")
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

	group, err := entity.NewGroup("Natal 2026")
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

	group, err := entity.NewGroup("Natal 2026")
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

	group, err := entity.NewGroup("Natal 2026")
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
