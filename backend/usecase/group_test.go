//go:build integration

package usecase_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"maps"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/parmalt/backend/db/fixtures"
	"github.com/parmalt/backend/entity"
	"github.com/parmalt/backend/usecase"
)

// TestCreate roda as regras da criação na mesma tabela: o caso que passa
// confere o que ficou no banco; os que falham conferem a regra que barrou e
// que nada foi gravado.
func TestCreate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name             string
		groupName        string
		participantNames []string
		// O combinado do presente: nulos são o "Livre" da tela e o grupo sem
		// dia marcado.
		suggestedValueCents *int
		exchangeDate        *time.Time
		// wantErr é a regra que tem de barrar; vazio significa que tem que gravar.
		wantErr error
	}{
		{
			name:             "Should store the group with its participants",
			groupName:        "Natal 2026",
			participantNames: []string{"Ana", "Bia", "Caio"},
		},
		{
			name:                "Should store the suggested value and the exchange date",
			groupName:           "Com combinado",
			participantNames:    []string{"Ana", "Bia", "Caio"},
			suggestedValueCents: pointerTo(5000),
			exchangeDate:        pointerTo(time.Date(2026, time.December, 24, 0, 0, 0, 0, time.UTC)),
		},
		{
			name:                "Should reject a suggested value of zero",
			groupName:           "Valor zerado",
			participantNames:    []string{"Ana", "Bia", "Caio"},
			suggestedValueCents: pointerTo(0),
			wantErr:             usecase.ErrInvalidSuggestedValue,
		},
		{
			name:                "Should reject a negative suggested value",
			groupName:           "Valor negativo",
			participantNames:    []string{"Ana", "Bia", "Caio"},
			suggestedValueCents: pointerTo(-100),
			wantErr:             usecase.ErrInvalidSuggestedValue,
		},
		{
			name:             "Should store a group with exactly the maximum of participants",
			groupName:        "No teto",
			participantNames: setupManyNames(t, usecase.MaxParticipants),
		},
		{
			name:             "Should reject more participants than the maximum",
			groupName:        "Passou do teto",
			participantNames: setupManyNames(t, usecase.MaxParticipants+1),
			wantErr:          usecase.ErrTooManyParticipants,
		},
		{
			name:             "Should reject a blank group name",
			groupName:        "   ",
			participantNames: []string{"Ana", "Bia", "Caio"},
			wantErr:          usecase.ErrNameRequired,
		},
		{
			name:             "Should reject fewer than three participants",
			groupName:        "Dupla",
			participantNames: []string{"Ana", "Bia"},
			wantErr:          usecase.ErrTooFewParticipants,
		},
		{
			name:             "Should reject a participant without a name",
			groupName:        "Com nome vazio",
			participantNames: []string{"Ana", "  ", "Caio"},
			wantErr:          usecase.ErrParticipantNoName,
		},
		{
			name:             "Should reject repeated names ignoring case",
			groupName:        "Repetidos",
			participantNames: []string{"Ana", "ANA", "Caio"},
			wantErr:          usecase.ErrDuplicateParticipant,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			createGroup := setupCreateGroup(t)

			group, participants := setupEntities(t, entity.NewGroupParams{
				Name:                tc.groupName,
				SuggestedValueCents: tc.suggestedValueCents,
				ExchangeDate:        tc.exchangeDate,
			}, tc.participantNames...)

			err := createGroup.Create(context.Background(), group, participants)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("want %v, got %v", tc.wantErr, err)
				}
				// A regra barrou, então não pode sobrar nada gravado.
				if total := countGroups(t, group.ID); total != 0 {
					t.Fatalf("the failure left %d group(s) stored", total)
				}
				if total := countParticipants(t, group.ID); total != 0 {
					t.Fatalf("the failure left %d participant(s) stored", total)
				}
				return
			}
			if err != nil {
				t.Fatalf("create: %v", err)
			}

			stored := findGroup(t, group.ID)
			if stored.Name != tc.groupName {
				t.Fatalf("want stored name %q, got %q", tc.groupName, stored.Name)
			}
			if got, want := centsOrZero(stored.SuggestedValueCents), centsOrZero(tc.suggestedValueCents); got != want {
				t.Fatalf("want stored suggested value %d, got %d", want, got)
			}
			if got, want := dayOrEmpty(stored.ExchangeDate), dayOrEmpty(tc.exchangeDate); got != want {
				t.Fatalf("want stored exchange date %q, got %q", want, got)
			}
			if total := countParticipants(t, group.ID); total != int64(len(tc.participantNames)) {
				t.Fatalf("want %d participants stored, got %d", len(tc.participantNames), total)
			}
		})
	}
}

// TestByLinkToken roda os casos de abrir o grupo pelo link: cada caso diz
// qual token vai ser usado e o que espera de volta.
func TestByLinkToken(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// token devolve o que vai ser procurado, a partir do grupo gravado.
		token func(stored entity.Group) string
		// wantErr é a regra que tem de barrar; vazio significa que tem que achar.
		wantErr error
		// validateFn confere o que voltou, quando acha.
		validateFn func(t *testing.T, group entity.Group, public []entity.PublicParticipant)
	}{
		{
			name:  "Should open the group by its link token",
			token: func(stored entity.Group) string { return stored.LinkToken },
			validateFn: func(t *testing.T, group entity.Group, public []entity.PublicParticipant) {
				want := []string{"Ana", "Bia", "Caio"}
				if len(public) != len(want) {
					t.Fatalf("want %d participants, got %d", len(want), len(public))
				}
				for i, name := range want {
					if public[i].Name != name {
						t.Fatalf("want %q at index %d, got %q", name, i, public[i].Name)
					}
					if public[i].HasDrawn {
						t.Fatalf("participant %q shows up as already drawn", public[i].Name)
					}
					if public[i].GroupID != group.ID {
						t.Fatalf("participant %q came from another group", public[i].Name)
					}
				}
			},
		},
		{
			name:    "Should reject a blank link token",
			token:   func(entity.Group) string { return "   " },
			wantErr: usecase.ErrTokenRequired,
		},
		{
			name:    "Should reject an unknown link token",
			token:   func(entity.Group) string { return "nao-existe-esse-token" },
			wantErr: usecase.ErrGroupNotFound,
		},
		{
			// O id do grupo não abre a tela de participar: só o link_token.
			name:    "Should reject the group id as a link token",
			token:   func(stored entity.Group) string { return stored.ID.String() },
			wantErr: usecase.ErrGroupNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			getGroup := setupGetGroup(t)

			stored, _ := fixtures.SeedGroup(t, testDB, "Abrir pelo link: "+tc.name, "Ana", "Bia", "Caio")

			group, public, err := getGroup.ByLinkToken(context.Background(), tc.token(stored))

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("want %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("by link token: %v", err)
			}

			if group.ID != stored.ID {
				t.Fatalf("want group %s, got %s", stored.ID, group.ID)
			}
			if group.Name != stored.Name {
				t.Fatalf("want name %q, got %q", stored.Name, group.Name)
			}
			tc.validateFn(t, group, public)
		})
	}
}

// TestDraw roda os casos do sorteio na mesma tabela: o estado do grupo antes
// do clique, quem clicou, e o que sai — o amigo e o token, ou o erro da regra.
func TestDraw(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// participantNames são os nomes do grupo gravado, em ordem.
		participantNames []string
		// arrange prepara sorteios já feitos e devolve o link e quem clica.
		// Sem ele, o link é o do grupo e quem clica é o primeiro da lista.
		arrange func(t *testing.T, group entity.Group, people []entity.Participant) (string, uuid.UUID)
		// wantErr é a sentinela esperada; vazio significa que tem que sortear.
		wantErr error
		// validateFn confere o amigo tirado, quando o sorteio dá certo.
		validateFn func(t *testing.T, people []entity.Participant, friend entity.Participant)
	}{
		{
			name:             "Should draw someone else from the group",
			participantNames: []string{"Ana", "Bia", "Caio"},
			validateFn: func(t *testing.T, people []entity.Participant, friend entity.Participant) {
				if friend.ID == people[0].ID {
					t.Fatal("the participant drew themselves")
				}
				if friend.ID != people[1].ID && friend.ID != people[2].ID {
					t.Fatalf("the friend %q is not in the group", friend.Name)
				}
			},
		},
		{
			// Regra da penúltima pessoa: faltam Caio e Davi sortearem, e Caio
			// pode escolher entre Bia e Davi. Tem de ser Davi — se tirasse
			// Bia, Davi ficaria só com o próprio nome na urna.
			name:             "Should take the other pending person when only two are left to draw",
			participantNames: []string{"Ana", "Bia", "Caio", "Davi"},
			arrange: func(t *testing.T, group entity.Group, people []entity.Participant) (string, uuid.UUID) {
				ana, bia, caio := people[0], people[1], people[2]
				fixtures.MarkDrawn(t, testDB, ana, caio)
				fixtures.MarkDrawn(t, testDB, bia, ana)
				return group.LinkToken, caio.ID
			},
			validateFn: func(t *testing.T, people []entity.Participant, friend entity.Participant) {
				davi := people[3]
				if friend.ID != davi.ID {
					t.Fatalf("want the last pending person (%q), got %q", davi.Name, friend.Name)
				}
			},
		},
		{
			name:             "Should refuse a second draw for the same person",
			participantNames: []string{"Ana", "Bia", "Caio"},
			arrange: func(t *testing.T, group entity.Group, people []entity.Participant) (string, uuid.UUID) {
				fixtures.MarkDrawn(t, testDB, people[0], people[1])
				return group.LinkToken, people[0].ID
			},
			wantErr: usecase.ErrAlreadyDrawn,
		},
		{
			name:             "Should refuse a link that does not exist",
			participantNames: []string{"Ana", "Bia", "Caio"},
			arrange: func(t *testing.T, group entity.Group, people []entity.Participant) (string, uuid.UUID) {
				return "nao-existe-esse-token", people[0].ID
			},
			wantErr: usecase.ErrGroupNotFound,
		},
		{
			// O id do grupo não abre nada, nem para sortear.
			name:             "Should refuse the group id in place of the link token",
			participantNames: []string{"Ana", "Bia", "Caio"},
			arrange: func(t *testing.T, group entity.Group, people []entity.Participant) (string, uuid.UUID) {
				return group.ID.String(), people[0].ID
			},
			wantErr: usecase.ErrGroupNotFound,
		},
		{
			name:             "Should refuse someone from another group",
			participantNames: []string{"Ana", "Bia", "Caio"},
			arrange: func(t *testing.T, group entity.Group, people []entity.Participant) (string, uuid.UUID) {
				_, others := setupSeededGroup(t, "Outro grupo: draw", "Davi", "Elis", "Fabio")
				return group.LinkToken, others[0].ID
			},
			wantErr: usecase.ErrParticipantNotFound,
		},
		{
			name:             "Should refuse a blank link token",
			participantNames: []string{"Ana", "Bia", "Caio"},
			arrange: func(t *testing.T, group entity.Group, people []entity.Participant) (string, uuid.UUID) {
				return "   ", people[0].ID
			},
			wantErr: usecase.ErrTokenRequired,
		},
		{
			name:             "Should refuse a missing participant id",
			participantNames: []string{"Ana", "Bia", "Caio"},
			arrange: func(t *testing.T, group entity.Group, people []entity.Participant) (string, uuid.UUID) {
				return group.LinkToken, uuid.Nil
			},
			wantErr: usecase.ErrParticipantRequired,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			draw := setupDrawFriend(t)

			group, people := setupSeededGroup(t, "Draw: "+tc.name, tc.participantNames...)

			token, drawerID := group.LinkToken, people[0].ID
			if tc.arrange != nil {
				token, drawerID = tc.arrange(t, group, people)
			}

			// Estado antes do clique: a recusa não pode mexer em nada.
			before := snapshotDraws(t, group.ID)

			friend, resultToken, err := draw.Draw(context.Background(), token, drawerID)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("want %v, got %v", tc.wantErr, err)
				}
				// Nada pode ter sido gravado quando a regra recusa.
				if after := snapshotDraws(t, group.ID); !maps.Equal(after, before) {
					t.Fatalf("the refused draw changed the database: %v, was %v", after, before)
				}
				return
			}
			if err != nil {
				t.Fatalf("draw: %v", err)
			}

			tc.validateFn(t, people, friend)

			// O que ficou no banco tem de bater com o que saiu da chamada, e
			// do token só o hash pode estar lá.
			stored := findParticipant(t, drawerID)
			if stored.FriendID == nil || *stored.FriendID != friend.ID {
				t.Fatalf("want friend_id %v stored, got %v", friend.ID, stored.FriendID)
			}
			if stored.DrawnAt == nil {
				t.Fatal("the draw was stored without drawn_at")
			}
			wantHash := sha256.Sum256([]byte(resultToken))
			if !bytes.Equal(stored.TokenHash, wantHash[:]) {
				t.Fatal("the stored token_hash is not the sha256 of the returned token")
			}
		})
	}
}

// TestDrawClosesTheCircle faz todo mundo sortear, um depois do outro, e
// confere que o amigo secreto fecha: ninguém tira a si mesmo, ninguém é
// tirado duas vezes e ninguém fica sem nome na urna no fim — é a regra da
// penúltima pessoa que garante a última parte.
func TestDrawClosesTheCircle(t *testing.T) {
	t.Parallel()

	draw := setupDrawFriend(t)
	group, people := setupSeededGroup(t, "Circle", "Ana", "Bia", "Caio", "Davi", "Elis")

	friends := make(map[uuid.UUID]uuid.UUID, len(people))
	tokens := make(map[string]struct{}, len(people))

	for _, p := range people {
		friend, token, err := draw.Draw(context.Background(), group.LinkToken, p.ID)
		if err != nil {
			t.Fatalf("%q could not draw: %v", p.Name, err)
		}
		if friend.ID == p.ID {
			t.Fatalf("%q drew themselves", p.Name)
		}
		if taken, repeated := friends[friend.ID]; repeated {
			t.Fatalf("%q was drawn twice, also by %v", friend.Name, taken)
		}
		if _, repeated := tokens[token]; repeated {
			t.Fatalf("the same result token came out twice")
		}
		friends[friend.ID] = p.ID
		tokens[token] = struct{}{}
	}

	if len(friends) != len(people) {
		t.Fatalf("want %d friends drawn, got %d", len(people), len(friends))
	}
	for _, p := range people {
		if _, drawn := friends[p.ID]; !drawn {
			t.Fatalf("%q was left without anyone drawing them", p.Name)
		}
	}
}

// TestByResultToken roda os casos de rever o resultado: o token do sorteio é
// a única chave, e o que não casa com ele não vê nada.
func TestByResultToken(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// arrange devolve o link e o token do sorteio a usar na consulta, a
		// partir do grupo gravado e do sorteio que a Ana acabou de fazer.
		arrange func(t *testing.T, group entity.Group, drawn string) (string, string)
		// wantErr é a sentinela esperada; vazio significa que tem que mostrar.
		wantErr error
	}{
		{
			name: "Should show the draw again to whoever has the token",
		},
		{
			name: "Should refuse another token",
			arrange: func(t *testing.T, group entity.Group, drawn string) (string, string) {
				return group.LinkToken, "RW54jtfPCGwcT0xNcg1mSS4cVOTgqESXYo8-7Fn8ZTk"
			},
			wantErr: usecase.ErrResultNotFound,
		},
		{
			// Token de sorteio de outro grupo não abre este: a busca é dentro
			// do grupo do link.
			name: "Should refuse a token from another group",
			arrange: func(t *testing.T, group entity.Group, drawn string) (string, string) {
				other, people := setupSeededGroup(t, "Outro grupo: result", "Davi", "Elis", "Fabio")
				_, otherToken, err := setupDrawFriend(t).Draw(context.Background(), other.LinkToken, people[0].ID)
				if err != nil {
					t.Fatalf("draw in the other group: %v", err)
				}
				return group.LinkToken, otherToken
			},
			wantErr: usecase.ErrResultNotFound,
		},
		{
			name: "Should refuse a blank result token",
			arrange: func(t *testing.T, group entity.Group, drawn string) (string, string) {
				return group.LinkToken, "   "
			},
			wantErr: usecase.ErrResultTokenRequired,
		},
		{
			name: "Should refuse a blank link token",
			arrange: func(t *testing.T, group entity.Group, drawn string) (string, string) {
				return "   ", drawn
			},
			wantErr: usecase.ErrTokenRequired,
		},
		{
			name: "Should refuse a link that does not exist",
			arrange: func(t *testing.T, group entity.Group, drawn string) (string, string) {
				return "nao-existe-esse-token", drawn
			},
			wantErr: usecase.ErrGroupNotFound,
		},
		{
			// O id do grupo não abre nada, nem com o token do sorteio na mão.
			name: "Should refuse the group id in place of the link token",
			arrange: func(t *testing.T, group entity.Group, drawn string) (string, string) {
				return group.ID.String(), drawn
			},
			wantErr: usecase.ErrGroupNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			group, people := setupSeededGroup(t, "Result: "+tc.name, "Ana", "Bia", "Caio")
			ana := people[0]

			friend, drawn, err := setupDrawFriend(t).Draw(context.Background(), group.LinkToken, ana.ID)
			if err != nil {
				t.Fatalf("draw: %v", err)
			}

			token, resultToken := group.LinkToken, drawn
			if tc.arrange != nil {
				token, resultToken = tc.arrange(t, group, drawn)
			}

			drawer, shown, err := setupGetResult(t).ByResultToken(context.Background(), token, resultToken)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("want %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("by result token: %v", err)
			}

			if drawer.ID != ana.ID {
				t.Fatalf("want the draw of %q, got %q", ana.Name, drawer.Name)
			}
			if shown.ID != friend.ID || shown.Name != friend.Name {
				t.Fatalf("want the friend %q, got %q", friend.Name, shown.Name)
			}
		})
	}
}
