package entity_test

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/parmalt/backend/entity"
)

// TestNewGroup confere o que o entity preenche sozinho, o que ele só carrega
// adiante e o horário que ele joga fora da data da troca. O nome chega como
// veio: aparar e recusar vazio é do dto e do usecase.
func TestNewGroup(t *testing.T) {
	t.Parallel()

	cents := 5000
	day := time.Date(2026, time.December, 24, 0, 0, 0, 0, time.UTC)
	// Mesmo dia, mas de tarde e num fuso a oeste de UTC: é o que chegaria de
	// um navegador no Brasil se a tela mandasse a hora junto.
	afternoon := time.Date(2026, time.December, 24, 15, 30, 0, 0, time.FixedZone("BRT", -3*60*60))

	cases := []struct {
		name   string
		params entity.NewGroupParams
		// wantExchangeDate é o dia esperado em YYYY-MM-DD; vazio é sem data.
		wantExchangeDate string
	}{
		{
			name:   "Should keep the given name",
			params: entity.NewGroupParams{Name: "Natal 2026"},
		},
		{
			name:   "Should not judge a blank name",
			params: entity.NewGroupParams{Name: "   "},
		},
		{
			name: "Should keep the suggested value and the exchange date",
			params: entity.NewGroupParams{
				Name:                "Natal 2026",
				SuggestedValueCents: &cents,
				ExchangeDate:        &day,
			},
			wantExchangeDate: "2026-12-24",
		},
		{
			name: "Should drop the time from the exchange date",
			params: entity.NewGroupParams{
				Name:         "Natal 2026",
				ExchangeDate: &afternoon,
			},
			wantExchangeDate: "2026-12-24",
		},
		{
			name:   "Should leave the group without a value and without a date",
			params: entity.NewGroupParams{Name: "Natal 2026"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			before := time.Now().UTC()
			group, err := entity.NewGroup(tc.params)
			if err != nil {
				t.Fatalf("new group: %v", err)
			}

			if group.Name != tc.params.Name {
				t.Fatalf("want name %q, got %q", tc.params.Name, group.Name)
			}
			if group.SuggestedValueCents != tc.params.SuggestedValueCents {
				t.Fatalf("the suggested value did not come through: %v", group.SuggestedValueCents)
			}
			if got := formatDay(group.ExchangeDate); got != tc.wantExchangeDate {
				t.Fatalf("want exchange date %q, got %q", tc.wantExchangeDate, got)
			}
			if group.ExchangeDate != nil {
				date := *group.ExchangeDate
				if date.Hour() != 0 || date.Minute() != 0 || date.Location() != time.UTC {
					t.Fatalf("want the exchange date at midnight UTC, got %s", date)
				}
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

// formatDay põe a data da troca no formato do teste. Sem data vira string
// vazia, que é como a tabela diz "esse grupo não marcou o dia".
func formatDay(date *time.Time) string {
	if date == nil {
		return ""
	}
	return date.Format("2006-01-02")
}

// Fica de fora da tabela porque precisa de dois grupos para comparar.
func TestNewGroupLinkToken(t *testing.T) {
	t.Parallel()

	first, err := entity.NewGroup(entity.NewGroupParams{Name: "Grupo A"})
	if err != nil {
		t.Fatalf("new first group: %v", err)
	}
	second, err := entity.NewGroup(entity.NewGroupParams{Name: "Grupo B"})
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
