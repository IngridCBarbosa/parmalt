//go:build integration

package persist_test

import (
	"context"
	"errors"
	"testing"
	"time"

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
			name: "Should store the suggested value and the exchange date",
			arrange: func(t *testing.T, _ *persist.GroupRepository) entity.Group {
				group := fixtures.NewGroup(t, "Com combinado")
				group.SuggestedValueCents = pointerTo(5000)
				group.ExchangeDate = pointerTo(time.Date(2026, time.December, 24, 0, 0, 0, 0, time.UTC))
				return group
			},
		},
		{
			// O CHECK suggested_value_cents > 0 barra no banco, mesmo que a
			// aplicação deixe passar.
			name: "Should reject a suggested value of zero",
			arrange: func(t *testing.T, _ *persist.GroupRepository) entity.Group {
				group := fixtures.NewGroup(t, "Valor zerado")
				group.SuggestedValueCents = pointerTo(0)
				return group
			},
			wantAnyErr: true,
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
			if got, want := centsOrZero(stored.SuggestedValueCents), centsOrZero(group.SuggestedValueCents); got != want {
				t.Fatalf("want suggested value %d, got %d", want, got)
			}
			if got, want := dayOrEmpty(stored.ExchangeDate), dayOrEmpty(group.ExchangeDate); got != want {
				t.Fatalf("want exchange date %q, got %q", want, got)
			}
		})
	}
}

// TestGroupFindByLinkToken confere a busca pelo código que vai na URL.
func TestGroupFindByLinkToken(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// token devolve o que vai ser procurado, a partir do grupo gravado.
		token func(stored entity.Group) string
		// wantErr é a sentinela esperada; vazio significa que tem que achar.
		wantErr error
	}{
		{
			name:  "Should find the group by its link_token",
			token: func(stored entity.Group) string { return stored.LinkToken },
		},
		{
			name:    "Should not find a group by an unknown token",
			token:   func(entity.Group) string { return "nao-existe-esse-token" },
			wantErr: persist.ErrGroupNotFound,
		},
		{
			// O id não abre o grupo: só o link_token.
			name:    "Should not find a group by its id",
			token:   func(stored entity.Group) string { return stored.ID.String() },
			wantErr: persist.ErrGroupNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := setupGroups(t)

			stored := setupStoredGroup(t, "Busca por token: "+tc.name)

			found, err := repo.FindByLinkToken(context.Background(), tc.token(stored))

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("want %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("find group by link_token: %v", err)
			}

			if found.ID != stored.ID {
				t.Fatalf("want group %s, got %s", stored.ID, found.ID)
			}
			if found.Name != stored.Name {
				t.Fatalf("want name %q, got %q", stored.Name, found.Name)
			}
		})
	}
}

// TestGroupLockByLinkToken confere a busca que tranca a linha do grupo. A
// trava em si — duas transações em fila — está em TestLockQueuesDraws.
func TestGroupLockByLinkToken(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// token devolve o que vai ser procurado, a partir do grupo gravado.
		token func(stored entity.Group) string
		// inTransaction diz se a busca corre dentro de
		// db.Manager.WithTransaction, o único lugar onde a trava vale.
		inTransaction bool
		// wantErr é a sentinela esperada; vazio significa que tem que achar.
		wantErr error
	}{
		{
			name:          "Should find and lock the group inside a transaction",
			token:         func(stored entity.Group) string { return stored.LinkToken },
			inTransaction: true,
		},
		{
			name:  "Should find the group outside a transaction",
			token: func(stored entity.Group) string { return stored.LinkToken },
		},
		{
			name:          "Should not find a group by an unknown token",
			token:         func(entity.Group) string { return "nao-existe-esse-token" },
			inTransaction: true,
			wantErr:       persist.ErrGroupNotFound,
		},
		{
			// O id não abre o grupo nem para sortear: só o link_token.
			name:          "Should not find a group by its id",
			token:         func(stored entity.Group) string { return stored.ID.String() },
			inTransaction: true,
			wantErr:       persist.ErrGroupNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			transaction, groups, _ := setupTransaction(t)

			stored := setupStoredGroup(t, "Trava por token: "+tc.name)

			var (
				found entity.Group
				err   error
			)

			lock := func(ctx context.Context) error {
				found, err = groups.LockByLinkToken(ctx, tc.token(stored))
				return err
			}

			if tc.inTransaction {
				// O erro da trava sai pelo err de fora; o Do só desfaz.
				_ = transaction.WithTransaction(context.Background(), lock)
			} else {
				_ = lock(context.Background())
			}

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("want %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("lock group by link_token: %v", err)
			}

			if found.ID != stored.ID || found.Name != stored.Name {
				t.Fatalf("want group %q (%s), got %q (%s)", stored.Name, stored.ID, found.Name, found.ID)
			}
		})
	}
}
