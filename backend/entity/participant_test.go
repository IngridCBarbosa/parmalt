package entity_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/parmalt/backend/entity"
)

// TestNewParticipants confere a montagem da lista: um participante por nome,
// na ordem, todos no grupo e ninguém com amigo sorteado.
func TestNewParticipants(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name             string
		participantNames []string
	}{
		{
			name:             "Should build one participant per name",
			participantNames: []string{"Ana", "Bia", "Caio"},
		},
		{
			// Recusar nome vazio é do usecase, então o entity não some com ele.
			name:             "Should keep a blank name in the list",
			participantNames: []string{"Ana", "", "Caio"},
		},
		{
			name:             "Should build an empty list from no names",
			participantNames: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			group, err := entity.NewGroup("Natal 2026")
			if err != nil {
				t.Fatalf("new group: %v", err)
			}

			participants := entity.NewParticipants(group, tc.participantNames)

			if len(participants) != len(tc.participantNames) {
				t.Fatalf("want %d participants, got %d", len(tc.participantNames), len(participants))
			}
			for i, p := range participants {
				if p.Name != tc.participantNames[i] {
					t.Fatalf("want %q at index %d, got %q", tc.participantNames[i], i, p.Name)
				}
				if p.ID == uuid.Nil {
					t.Fatalf("participant %q came without an id", p.Name)
				}
				if p.GroupID != group.ID {
					t.Fatalf("participant %q ended up in another group", p.Name)
				}
				if !p.CreatedAt.Equal(group.CreatedAt) {
					t.Fatalf("participant %q has created_at %s, want the group's %s", p.Name, p.CreatedAt, group.CreatedAt)
				}
				if p.HasDrawn() || p.DrawnAt != nil || p.TokenHash != nil {
					t.Fatalf("participant %q was born with the draw filled in", p.Name)
				}
			}
		})
	}
}
