package entity_test

import (
	"bytes"
	"crypto/sha256"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/parmalt/backend/entity"
)

// TestNewParticipants confere a montagem da lista: um participante por nome,
// na ordem, todos no grupo e ninguém com amigo sorteado.
func TestNewParticipants(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name             string
		participantNames []string
	}{
		{
			name:             "Should build one participant per name",
			participantNames: []string{"Ana", "Bia", "Caio"},
		},
		{
			// Recusar nome vazio é do usecase, então o entity não some com ele.
			name:             "Should keep a blank name in the list",
			participantNames: []string{"Ana", "", "Caio"},
		},
		{
			name:             "Should build an empty list from no names",
			participantNames: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			group, err := entity.NewGroup(entity.NewGroupParams{Name: "Natal 2026"})
			if err != nil {
				t.Fatalf("new group: %v", err)
			}

			participants := entity.NewParticipants(group, tc.participantNames)

			if len(participants) != len(tc.participantNames) {
				t.Fatalf("want %d participants, got %d", len(tc.participantNames), len(participants))
			}
			for i, p := range participants {
				if p.Name != tc.participantNames[i] {
					t.Fatalf("want %q at index %d, got %q", tc.participantNames[i], i, p.Name)
				}
				if p.ID == uuid.Nil {
					t.Fatalf("participant %q came without an id", p.Name)
				}
				if p.GroupID != group.ID {
					t.Fatalf("participant %q ended up in another group", p.Name)
				}
				if !p.CreatedAt.Equal(group.CreatedAt) {
					t.Fatalf("participant %q has created_at %s, want the group's %s", p.Name, p.CreatedAt, group.CreatedAt)
				}
				if p.HasDrawn() || p.DrawnAt != nil || p.TokenHash != nil {
					t.Fatalf("participant %q was born with the draw filled in", p.Name)
				}
			}
		})
	}
}

// TestParticipantDraw confere o que o sorteio escreve no participante e o
// token que ele devolve. Cada caso roda o mesmo sorteio e olha uma coisa.
func TestParticipantDraw(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		validateFn func(t *testing.T, drawer, friend entity.Participant, token string)
	}{
		{
			name: "Should fill the friend, the time and the token hash together",
			validateFn: func(t *testing.T, drawer, friend entity.Participant, token string) {
				if !drawer.HasDrawn() {
					t.Fatalf("the participant still shows up as not drawn")
				}
				if drawer.FriendID == nil || *drawer.FriendID != friend.ID {
					t.Fatalf("want the friend %v, got %v", friend.ID, drawer.FriendID)
				}
				if drawer.DrawnAt == nil {
					t.Fatalf("the draw came without drawn_at")
				}
				if drawer.DrawnAt.Location() != time.UTC {
					t.Fatalf("want drawn_at in UTC, got %s", drawer.DrawnAt.Location())
				}
				if len(drawer.TokenHash) == 0 {
					t.Fatalf("the draw came without token_hash")
				}
			},
		},
		{
			// No banco fica só o hash: com ele não se monta o token de volta.
			name: "Should store only the hash of the returned token",
			validateFn: func(t *testing.T, drawer, _ entity.Participant, token string) {
				want := sha256.Sum256([]byte(token))
				if !bytes.Equal(drawer.TokenHash, want[:]) {
					t.Fatalf("token_hash is not the sha256 of the returned token")
				}
				if bytes.Contains(drawer.TokenHash, []byte(token)) {
					t.Fatalf("the plain token ended up inside token_hash")
				}
			},
		},
		{
			name: "Should return a token long enough to not be guessed",
			validateFn: func(t *testing.T, _, _ entity.Participant, token string) {
				// 32 bytes em base64url sem padding dão 43 caracteres.
				if len(token) != 43 {
					t.Fatalf("want a 43-character token, got %d: %q", len(token), token)
				}
			},
		},
		{
			name: "Should return a different token on every draw",
			validateFn: func(t *testing.T, drawer, friend entity.Participant, token string) {
				other := drawer
				other.FriendID = nil

				again, err := other.Draw(friend)
				if err != nil {
					t.Fatalf("draw again: %v", err)
				}
				if again == token {
					t.Fatalf("the same token came out twice: %q", token)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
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

			tc.validateFn(t, drawer, friend, token)
		})
	}
}

// TestParticipantMatchesToken confere a conferência do token do sorteio: ela
// é o que libera rever o resultado, então só pode aceitar o token exato.
func TestParticipantMatchesToken(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// token devolve o que vai ser conferido, a partir do token do sorteio.
		token func(drawn string) string
		// notDrawn confere em quem ainda não sorteou.
		notDrawn bool
		want     bool
	}{
		{
			name:  "Should accept the token handed out in the draw",
			token: func(drawn string) string { return drawn },
			want:  true,
		},
		{
			name:  "Should refuse another token",
			token: func(string) string { return "RW54jtfPCGwcT0xNcg1mSS4cVOTgqESXYo8-7Fn8ZTk" },
			want:  false,
		},
		{
			// Um caractere a menos já não é o token.
			name:  "Should refuse a token missing its last character",
			token: func(drawn string) string { return drawn[:len(drawn)-1] },
			want:  false,
		},
		{
			name:  "Should refuse a blank token",
			token: func(string) string { return "" },
			want:  false,
		},
		{
			name:     "Should refuse any token from someone who has not drawn",
			token:    func(drawn string) string { return drawn },
			notDrawn: true,
			want:     false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			group, err := entity.NewGroup(entity.NewGroupParams{Name: "Natal 2026"})
			if err != nil {
				t.Fatalf("new group: %v", err)
			}

			people := entity.NewParticipants(group, []string{"Ana", "Bia"})
			drawer, friend := people[0], people[1]

			drawn, err := drawer.Draw(friend)
			if err != nil {
				t.Fatalf("draw: %v", err)
			}

			subject := drawer
			if tc.notDrawn {
				subject = friend
			}

			if got := subject.MatchesToken(tc.token(drawn)); got != tc.want {
				t.Fatalf("want %v, got %v", tc.want, got)
			}
		})
	}
}
