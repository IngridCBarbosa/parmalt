//go:build integration

package persist_test

import (
	"context"
	"testing"

	"github.com/parmalt/backend/db/fixtures"
)

// Os dois repositórios chamados dentro de Do compartilham a transação: ou os
// dois gravam, ou nenhum grava.
func TestManagerDo(t *testing.T) {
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

			err := transaction.Do(context.Background(), func(ctx context.Context) error {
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
