//go:build integration

package persist_test

import (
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
