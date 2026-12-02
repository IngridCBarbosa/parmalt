//go:build integration

package persist_test

import (
	"context"
	"errors"
	"testing"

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
