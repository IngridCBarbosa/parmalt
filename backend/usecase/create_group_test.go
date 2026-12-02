//go:build integration

package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/parmalt/backend/usecase"
)

// TestExecute roda as regras da criação na mesma tabela: o caso que passa
// confere o que ficou no banco; os que falham conferem a regra que barrou e
// que nada foi gravado.
func TestExecute(t *testing.T) {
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

			err := createGroup.Execute(context.Background(), group, participants)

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
				t.Fatalf("execute: %v", err)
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
