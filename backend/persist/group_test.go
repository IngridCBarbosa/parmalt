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

// TestGroupCreate cobre todos os casos de Create numa tabela: cada caso monta
// o grupo que vai ser gravado e diz o que espera de volta.
func TestGroupCreate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// arrange devolve o grupo a gravar, e pode deixar o banco pronto antes.
		arrange func(t *testing.T, repo *persist.GroupRepository) entity.Group
		// wantErr é a sentinela esperada; wantAnyErr é para o erro que vem do
		// banco sem sentinela própria. Os dois vazios: tem que gravar.
		wantErr    error
		wantAnyErr bool
	}{
		{
			name: "Should store the group",
			arrange: func(t *testing.T, _ *persist.GroupRepository) entity.Group {
				return fixtures.NewGroup(t, "Natal 2026")
			},
		},
		{
			name: "Should reject a link_token that already exists",
			arrange: func(t *testing.T, repo *persist.GroupRepository) entity.Group {
				first := fixtures.NewGroup(t, "Primeiro grupo")
				if err := repo.Create(context.Background(), first); err != nil {
					t.Fatalf("create first group: %v", err)
				}

				second := fixtures.NewGroup(t, "Segundo grupo")
				second.LinkToken = first.LinkToken
				return second
			},
			wantErr: persist.ErrDuplicateLinkToken,
		},
		{
			// O CHECK length(trim(name)) > 0 barra no banco, mesmo que a
			// aplicação deixe passar.
			name: "Should reject a blank group name",
			arrange: func(t *testing.T, _ *persist.GroupRepository) entity.Group {
				return fixtures.NewGroup(t, "   ")
			},
			wantAnyErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := setupGroups(t)

			group := tc.arrange(t, repo)

			err := repo.Create(context.Background(), group)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("want %v, got %v", tc.wantErr, err)
				}
				return
			}
			if tc.wantAnyErr {
				if err == nil {
					t.Fatal("want an error, the database accepted the row")
				}
				return
			}
			if err != nil {
				t.Fatalf("create group: %v", err)
			}

			stored := findGroup(t, group.ID)
			if stored.Name != group.Name {
				t.Fatalf("want name %q, got %q", group.Name, stored.Name)
			}
			if stored.LinkToken != group.LinkToken {
				t.Fatalf("want link_token %q, got %q", group.LinkToken, stored.LinkToken)
			}
		})
	}
}

// A view é o que a tela de participar enxerga: nome e se já sorteou, nada mais.
func TestPublicParticipantsView(t *testing.T) {
	t.Parallel()

	group, _ := fixtures.SeedGroup(t, testDB, "View pública", "Ana", "Bia", "Caio")

	var public []entity.PublicParticipant
	err := testDB.WithContext(context.Background()).
		Where("group_id = ?", group.ID).
		Order("name").
		Find(&public).Error
	if err != nil {
		t.Fatalf("find view rows: %v", err)
	}

	if len(public) != 3 {
		t.Fatalf("want 3 rows in the view, got %d", len(public))
	}
	for _, p := range public {
		if p.HasDrawn {
			t.Fatalf("participant %q shows up as already drawn", p.Name)
		}
		if p.ID == uuid.Nil || p.Name == "" {
			t.Fatalf("incomplete view row: %+v", p)
		}
	}
}
