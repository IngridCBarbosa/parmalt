//go:build integration

package persist_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/parmalt/backend/db/fixtures"
	"github.com/parmalt/backend/entity"
	"github.com/parmalt/backend/persist"
)

// TestParticipantCreate roda todos os casos de Create na mesma tabela: cada
// caso diz quem vai ser gravado, o que espera de erro e, quando dá certo, o
// que tem de estar no banco depois.
func TestParticipantCreate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// participantNames são os nomes a gravar; vazio é a lista vazia.
		participantNames []string
		// wantErr é a sentinela esperada; vazio significa que tem que gravar.
		wantErr error
		// validateFn confere o que ficou no banco quando a gravação dá certo.
		validateFn func(t *testing.T, group entity.Group)
	}{
		{
			name:             "Should store the participants",
			participantNames: []string{"Ana", "Bia", "Caio"},
			validateFn: func(t *testing.T, group entity.Group) {
				if total := countParticipants(t, group.ID); total != 3 {
					t.Fatalf("want 3 participants stored, got %d", total)
				}
				for _, p := range findParticipants(t, group.ID) {
					if p.HasDrawn() {
						t.Fatalf("participant %q was born with a friend drawn", p.Name)
					}
					if p.DrawnAt != nil || p.TokenHash != nil {
						t.Fatalf("participant %q was born with drawn_at or token_hash set", p.Name)
					}
				}
			},
		},
		{
			name:             "Should reject repeated names ignoring case",
			participantNames: []string{"Ana", "ana", "Caio"},
			wantErr:          persist.ErrDuplicateParticipantName,
		},
		{
			name:             "Should reject an empty list",
			participantNames: nil,
			wantErr:          persist.ErrNoParticipants,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := setupParticipants(t)

			group := setupStoredGroup(t, "Participants: "+tc.name)
			participants := fixtures.NewParticipants(t, group, tc.participantNames...)

			err := repo.Create(context.Background(), participants)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("want %v, got %v", tc.wantErr, err)
				}
				if total := countParticipants(t, group.ID); total != 0 {
					t.Fatalf("the failure left %d participant(s) stored", total)
				}
				return
			}
			if err != nil {
				t.Fatalf("create participants: %v", err)
			}

			tc.validateFn(t, group)
		})
	}
}

// TestParticipantListPublicByGroup confere a leitura da view
// public_participants: é o que a tela de participar enxerga.
func TestParticipantListPublicByGroup(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// arrange grava o grupo do caso e devolve ele.
		arrange func(t *testing.T) entity.Group
		// validateFn confere a lista que voltou.
		validateFn func(t *testing.T, public []entity.PublicParticipant)
	}{
		{
			name: "Should list the participants in name order",
			arrange: func(t *testing.T) entity.Group {
				group, _ := fixtures.SeedGroup(t, testDB, "Lista pública", "Caio", "Ana", "Bia")
				return group
			},
			validateFn: func(t *testing.T, public []entity.PublicParticipant) {
				want := []string{"Ana", "Bia", "Caio"}
				if len(public) != len(want) {
					t.Fatalf("want %d participants, got %d", len(want), len(public))
				}
				for i, name := range want {
					if public[i].Name != name {
						t.Fatalf("want %q at index %d, got %q", name, i, public[i].Name)
					}
					if public[i].ID == uuid.Nil {
						t.Fatalf("participant %q came without an id", public[i].Name)
					}
					if public[i].HasDrawn {
						t.Fatalf("participant %q shows up as already drawn", public[i].Name)
					}
				}
			},
		},
		{
			name: "Should tell who has already drawn",
			arrange: func(t *testing.T) entity.Group {
				group, people := fixtures.SeedGroup(t, testDB, "Com sorteio feito", "Ana", "Bia", "Caio")
				fixtures.MarkDrawn(t, testDB, people[0], people[1])
				return group
			},
			validateFn: func(t *testing.T, public []entity.PublicParticipant) {
				drawn := map[string]bool{}
				for _, p := range public {
					drawn[p.Name] = p.HasDrawn
				}
				if !drawn["Ana"] {
					t.Fatal("Ana has drawn but the view says she has not")
				}
				if drawn["Bia"] || drawn["Caio"] {
					t.Fatal("the view says somebody drew who has not drawn")
				}
			},
		},
		{
			name: "Should return an empty list for a group without participants",
			arrange: func(t *testing.T) entity.Group {
				return setupStoredGroup(t, "Sem participantes")
			},
			validateFn: func(t *testing.T, public []entity.PublicParticipant) {
				if len(public) != 0 {
					t.Fatalf("want an empty list, got %d participants", len(public))
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := setupParticipants(t)

			group := tc.arrange(t)

			public, err := repo.ListPublicByGroup(context.Background(), group.ID)
			if err != nil {
				t.Fatalf("list public participants: %v", err)
			}

			tc.validateFn(t, public)
		})
	}
}

// TestParticipantListByGroup roda os casos da lista interna, a que o sorteio
// usa: ela mostra quem já foi tirado, ao contrário da lista da tela.
func TestParticipantListByGroup(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// participantNames são os nomes do grupo gravado.
		participantNames []string
		// arrange prepara o estado do sorteio antes da leitura.
		arrange func(t *testing.T, people []entity.Participant)
		// validateFn confere o que a leitura devolveu.
		validateFn func(t *testing.T, people []entity.Participant)
	}{
		{
			name:             "Should list the participants in name order",
			participantNames: []string{"Caio", "Ana", "Bia"},
			validateFn: func(t *testing.T, people []entity.Participant) {
				want := []string{"Ana", "Bia", "Caio"}
				if len(people) != len(want) {
					t.Fatalf("want %d participants, got %d", len(want), len(people))
				}
				for i, name := range want {
					if people[i].Name != name {
						t.Fatalf("want %q at index %d, got %q", name, i, people[i].Name)
					}
				}
			},
		},
		{
			name:             "Should list who each participant drew",
			participantNames: []string{"Ana", "Bia", "Caio"},
			arrange: func(t *testing.T, people []entity.Participant) {
				// Ana tirou Caio; os outros dois ainda não sortearam.
				fixtures.MarkDrawn(t, testDB, people[0], people[2])
			},
			validateFn: func(t *testing.T, people []entity.Participant) {
				ana, caio := people[0], people[2]
				if !ana.HasDrawn() || *ana.FriendID != caio.ID {
					t.Fatalf("want Ana with Caio drawn, got %+v", ana)
				}
				if len(ana.TokenHash) == 0 || ana.DrawnAt == nil {
					t.Fatalf("Ana came without drawn_at or token_hash: %+v", ana)
				}
				for _, p := range people[1:] {
					if p.HasDrawn() {
						t.Fatalf("%q shows up as drawn", p.Name)
					}
				}
			},
		},
		{
			name:             "Should return an empty list for a group without participants",
			participantNames: nil,
			validateFn: func(t *testing.T, people []entity.Participant) {
				if len(people) != 0 {
					t.Fatalf("want an empty list, got %d participants", len(people))
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			group, people := setupSeededGroup(t, "List internal: "+tc.name, tc.participantNames...)
			// Um grupo vizinho: a leitura não pode pegar gente dele.
			setupSeededGroup(t, "Neighbour: "+tc.name, "Davi", "Elis", "Fabio")

			if tc.arrange != nil {
				tc.arrange(t, people)
			}

			stored, err := setupParticipants(t).ListByGroup(context.Background(), group.ID)
			if err != nil {
				t.Fatalf("list participants: %v", err)
			}
			for _, p := range stored {
				if p.GroupID != group.ID {
					t.Fatalf("participant %q came from another group", p.Name)
				}
			}

			tc.validateFn(t, stored)
		})
	}
}

// TestParticipantSaveDraw roda os casos da gravação do sorteio: os três
// campos entram juntos, e o que o banco não permite é recusado.
func TestParticipantSaveDraw(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// arrange prepara o banco e devolve o sorteio a gravar.
		arrange func(t *testing.T, people []entity.Participant) entity.Participant
		// wantErr é a sentinela esperada; vazio significa que tem que gravar.
		wantErr error
		// wantRejected é erro esperado sem sentinela: recusa do próprio banco.
		wantRejected bool
	}{
		{
			name: "Should store the three draw fields together",
			arrange: func(t *testing.T, people []entity.Participant) entity.Participant {
				drawer := people[0]
				if _, err := drawer.Draw(people[1]); err != nil {
					t.Fatalf("draw: %v", err)
				}
				return drawer
			},
		},
		{
			name: "Should reject a second draw for the same participant",
			arrange: func(t *testing.T, people []entity.Participant) entity.Participant {
				// Ana já sorteou Bia; agora tenta sortear Caio.
				fixtures.MarkDrawn(t, testDB, people[0], people[1])

				drawer := people[0]
				if _, err := drawer.Draw(people[2]); err != nil {
					t.Fatalf("draw: %v", err)
				}
				return drawer
			},
			wantErr: persist.ErrAlreadyDrawn,
		},
		{
			name: "Should reject a friend that someone else already drew",
			arrange: func(t *testing.T, people []entity.Participant) entity.Participant {
				// Ana tirou Caio; Bia tenta tirar Caio também.
				fixtures.MarkDrawn(t, testDB, people[0], people[2])

				drawer := people[1]
				if _, err := drawer.Draw(people[2]); err != nil {
					t.Fatalf("draw: %v", err)
				}
				return drawer
			},
			wantErr: persist.ErrFriendAlreadyTaken,
		},
		{
			name: "Should reject a draw without the three fields filled in",
			arrange: func(t *testing.T, people []entity.Participant) entity.Participant {
				return people[0]
			},
			wantErr: persist.ErrIncompleteDraw,
		},
		{
			// O CHECK no_self_draw do banco é a última barreira: a regra de
			// não tirar a si mesmo é do usecase.
			name: "Should reject a participant drawing themselves",
			arrange: func(t *testing.T, people []entity.Participant) entity.Participant {
				drawer := people[0]
				if _, err := drawer.Draw(drawer); err != nil {
					t.Fatalf("draw: %v", err)
				}
				return drawer
			},
			wantRejected: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, people := setupSeededGroup(t, "Save draw: "+tc.name, "Ana", "Bia", "Caio")
			drawer := tc.arrange(t, people)

			err := setupParticipants(t).SaveDraw(context.Background(), drawer)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("want %v, got %v", tc.wantErr, err)
				}
				return
			}
			if tc.wantRejected {
				if err == nil {
					t.Fatal("want the database to reject the draw")
				}
				return
			}
			if err != nil {
				t.Fatalf("save draw: %v", err)
			}

			stored := findParticipant(t, drawer.ID)
			if stored.FriendID == nil || *stored.FriendID != *drawer.FriendID {
				t.Fatalf("want friend_id %v stored, got %v", drawer.FriendID, stored.FriendID)
			}
			if stored.DrawnAt == nil {
				t.Fatal("drawn_at was not stored")
			}
			if !bytes.Equal(stored.TokenHash, drawer.TokenHash) {
				t.Fatalf("token_hash was not stored as it came: %v", stored.TokenHash)
			}
		})
	}
}
