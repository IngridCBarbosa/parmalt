//go:build integration

package db_test

import (
	"context"
	"sync"
	"testing"

	"gorm.io/gorm"

	"github.com/parmalt/backend/db"
	"github.com/parmalt/backend/db/testdb"
)

// testDB é o Postgres do pacote, já com as migrations aplicadas pelo testdb.
var testDB *gorm.DB

func TestMain(m *testing.M) {
	testdb.Run(m, testdb.Postgres(&testDB))
}

// TestMigrate confere o runner que aplica as migrations: ele é o que sobe o
// schema em produção, na primeira subida de cada instância.
func TestMigrate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// validateFn confere o estado do banco depois de rodar o runner.
		validateFn func(t *testing.T, applied []string)
	}{
		{
			// O testdb já migrou ao subir o container, então aqui não sobra
			// nada pendente: é a prova de que rodar de novo não repete.
			name: "Should apply nothing when every migration is already in",
			validateFn: func(t *testing.T, applied []string) {
				if len(applied) != 0 {
					t.Fatalf("want nothing applied, got %v", applied)
				}
			},
		},
		{
			name: "Should have recorded the migrations it applied",
			validateFn: func(t *testing.T, _ []string) {
				var names []string
				err := testDB.Raw("SELECT name FROM schema_migrations ORDER BY name").Scan(&names).Error
				if err != nil {
					t.Fatalf("read schema_migrations: %v", err)
				}
				if len(names) == 0 {
					t.Fatal("schema_migrations is empty; nothing was recorded")
				}
				if names[0] != "001_create_tables_groups_and_participants.sql" {
					t.Fatalf("want the first migration recorded, got %q", names[0])
				}
			},
		},
		{
			// As tabelas e a view do schema têm de existir de verdade.
			name: "Should have created the tables and the view",
			validateFn: func(t *testing.T, _ []string) {
				for _, relation := range []string{"groups", "participants", "public_participants"} {
					var exists bool
					err := testDB.Raw("SELECT to_regclass(?) IS NOT NULL", relation).Scan(&exists).Error
					if err != nil {
						t.Fatalf("check %s: %v", relation, err)
					}
					if !exists {
						t.Fatalf("%s was not created", relation)
					}
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			applied, err := db.Migrate(context.Background(), testDB)
			if err != nil {
				t.Fatalf("migrate: %v", err)
			}

			tc.validateFn(t, applied)
		})
	}
}

// TestMigrateInParallel prova que duas instâncias subindo ao mesmo tempo não
// atropelam uma à outra: o advisory lock põe as transações em fila e só a
// primeira aplica o que falta.
func TestMigrateInParallel(t *testing.T) {
	t.Parallel()

	const instances = 4

	var (
		wait   sync.WaitGroup
		mutex  sync.Mutex
		errs   []error
		totals []int
	)

	wait.Add(instances)
	for range instances {
		go func() {
			defer wait.Done()

			applied, err := db.Migrate(context.Background(), testDB)

			mutex.Lock()
			defer mutex.Unlock()
			if err != nil {
				errs = append(errs, err)
				return
			}
			totals = append(totals, len(applied))
		}()
	}
	wait.Wait()

	if len(errs) > 0 {
		t.Fatalf("want every instance to succeed, got %v", errs)
	}
	for _, total := range totals {
		if total != 0 {
			t.Fatalf("an instance applied %d migration(s) that were already in", total)
		}
	}
}
