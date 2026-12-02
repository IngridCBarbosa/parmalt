//go:build integration

package usecase_test

import (
	"context"
	"errors"
	"testing"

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
		// wantErr é a regra que tem de barrar; vazio significa que tem que gravar.
		wantErr error
	}{
		{
			name:             "Should store the group with its participants",
			groupName:        "Natal 2026",
			participantNames: []string{"Ana", "Bia", "Caio"},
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

			group, participants := setupEntities(t, tc.groupName, tc.participantNames...)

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

			if stored := findGroup(t, group.ID); stored.Name != tc.groupName {
				t.Fatalf("want stored name %q, got %q", tc.groupName, stored.Name)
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
