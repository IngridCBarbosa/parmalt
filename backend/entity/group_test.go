package entity_test

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/parmalt/backend/entity"
)

// TestNewGroup confere o que o entity preenche sozinho. O nome chega como
// veio: aparar e recusar vazio é do dto e do usecase.
func TestNewGroup(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		groupName string
	}{
		{
			name:      "Should keep the given name",
			groupName: "Natal 2026",
		},
		{
			name:      "Should not judge a blank name",
			groupName: "   ",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			before := time.Now().UTC()
			group, err := entity.NewGroup(tc.groupName)
			if err != nil {
				t.Fatalf("new group: %v", err)
			}

			if group.Name != tc.groupName {
				t.Fatalf("want name %q, got %q", tc.groupName, group.Name)
			}
			if group.ID == uuid.Nil {
				t.Fatal("want a generated id")
			}
			if group.LinkToken == "" {
				t.Fatal("want a generated link_token")
			}
			if group.CreatedAt.Before(before) || group.CreatedAt.Location() != time.UTC {
				t.Fatalf("want created_at in UTC and not in the past, got %s", group.CreatedAt)
			}
		})
	}
}

// Fica de fora da tabela porque precisa de dois grupos para comparar.
func TestNewGroupLinkToken(t *testing.T) {
	t.Parallel()

	first, err := entity.NewGroup("Grupo A")
	if err != nil {
		t.Fatalf("new first group: %v", err)
	}
	second, err := entity.NewGroup("Grupo B")
	if err != nil {
		t.Fatalf("new second group: %v", err)
	}

	if first.LinkToken == second.LinkToken {
		t.Fatal("two groups got the same link_token")
	}
	// 16 bytes em base64url sem padding viram 22 caracteres.
	if len(first.LinkToken) != 22 {
		t.Fatalf("want a 22 character link_token, got %d (%q)", len(first.LinkToken), first.LinkToken)
	}
	if _, err := base64.RawURLEncoding.DecodeString(first.LinkToken); err != nil {
		t.Fatalf("link_token is not base64url: %v", err)
	}
	// O token não pode ser o id: quem adivinha o id não pode abrir o grupo.
	if first.LinkToken == first.ID.String() {
		t.Fatal("the link_token is the group id itself")
	}
}
