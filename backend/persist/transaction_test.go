//go:build integration

package persist_test

import (
	"context"
	"testing"
	"time"

	"github.com/parmalt/backend/db/fixtures"
)

// Os dois repositórios chamados dentro de Do compartilham a transação: ou os
// dois gravam, ou nenhum grava.
func TestManagerWithTransaction(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		// participantNames: nomes repetidos fazem a segunda gravação falhar.
		participantNames []string
		wantErr          bool
		// grupos e participantes esperados no banco no fim.
		wantGroups       int64
		wantParticipants int64
	}{
		{
			name:             "Should commit the group and the participants together",
			participantNames: []string{"Ana", "Bia", "Caio"},
			wantGroups:       1,
			wantParticipants: 3,
		},
		{
			name:             "Should roll back the group when the participants fail",
			participantNames: []string{"Ana", "Ana", "Caio"},
			wantErr:          true,
			wantGroups:       0,
			wantParticipants: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			transaction, groups, participants := setupTransaction(t)

			group := fixtures.NewGroup(t, "Transaction: "+tc.name)
			people := fixtures.NewParticipants(t, group, tc.participantNames...)

			err := transaction.WithTransaction(context.Background(), func(ctx context.Context) error {
				if err := groups.Create(ctx, group); err != nil {
					return err
				}
				return participants.Create(ctx, people)
			})

			if tc.wantErr && err == nil {
				t.Fatal("want the transaction to fail")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("transaction: %v", err)
			}

			if total := countGroups(t, group.ID); total != tc.wantGroups {
				t.Fatalf("want %d group(s) stored, got %d", tc.wantGroups, total)
			}
			if total := countParticipants(t, group.ID); total != tc.wantParticipants {
				t.Fatalf("want %d participant(s) stored, got %d", tc.wantParticipants, total)
			}
		})
	}
}

// TestLockQueuesDraws prova que a trava do grupo põe os sorteios em fila: a
// segunda transação só passa do LockByLinkToken quando a primeira comita, e
// por isso já vê o sorteio que ela gravou. Sem o FOR UPDATE ela leria a lista
// antiga e duas pessoas poderiam tirar o mesmo nome.
func TestLockQueuesDraws(t *testing.T) {
	t.Parallel()

	transaction, groups, participants := setupTransaction(t)
	group, people := setupSeededGroup(t, "Lock queue", "Ana", "Bia", "Caio")

	// locked avisa que a primeira transação já está com a trava na mão.
	locked := make(chan struct{})

	type observation struct {
		anaHasDrawn bool
		err         error
	}
	observed := make(chan observation, 1)

	// A segunda transação tenta trancar o mesmo grupo e fica esperando.
	go func() {
		<-locked

		var anaHasDrawn bool
		err := transaction.WithTransaction(context.Background(), func(ctx context.Context) error {
			found, err := groups.LockByLinkToken(ctx, group.LinkToken)
			if err != nil {
				return err
			}

			stored, err := participants.ListByGroup(ctx, found.ID)
			if err != nil {
				return err
			}
			for _, p := range stored {
				if p.ID == people[0].ID {
					anaHasDrawn = p.HasDrawn()
				}
			}
			return nil
		})
		observed <- observation{anaHasDrawn: anaHasDrawn, err: err}
	}()

	// A primeira transação tranca, segura a trava e só então grava o sorteio.
	err := transaction.WithTransaction(context.Background(), func(ctx context.Context) error {
		if _, err := groups.LockByLinkToken(ctx, group.LinkToken); err != nil {
			return err
		}
		close(locked)

		// Tempo para a segunda transação chegar na trava e ficar presa nela.
		time.Sleep(300 * time.Millisecond)

		drawer := people[0]
		if _, err := drawer.Draw(people[2]); err != nil {
			return err
		}
		return participants.SaveDraw(ctx, drawer)
	})
	if err != nil {
		t.Fatalf("first transaction: %v", err)
	}

	select {
	case got := <-observed:
		if got.err != nil {
			t.Fatalf("second transaction: %v", got.err)
		}
		if !got.anaHasDrawn {
			t.Fatal("the second transaction read the list before the first one committed")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the second transaction never got the lock")
	}
}
