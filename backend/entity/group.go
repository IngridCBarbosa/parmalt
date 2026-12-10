// Package entity contém os modelos mapeados para as tabelas do banco
// (ver db/migrations/001_create_tables_groups_and_participants.sql).
package entity

import (
	"time"

	"github.com/google/uuid"
)

// linkTokenBytes é o tamanho do código aleatório que vai na URL de participar.
const linkTokenBytes = 16

// Group é um amigo secreto.
//
// LinkToken é o código aleatório que vai na URL de participar — nunca o ID.
// É gerado na aplicação com crypto/rand.
//
// SuggestedValueCents é o valor sugerido do presente, em centavos
// (R$ 50,00 = 5000). Em centavos e inteiro porque dinheiro em float acumula
// erro de arredondamento. Nulo é o "Livre" da tela de criar o grupo.
//
// ExchangeDate é o dia da troca, sem horário: a coluna no banco é DATE.
// Nulo é o grupo que ainda não marcou o dia.
type Group struct {
	ID                  uuid.UUID  `json:"id"                     gorm:"column:id;type:uuid;primaryKey"`
	Name                string     `json:"name"                   gorm:"column:name;not null"`
	LinkToken           string     `json:"link_token"             gorm:"column:link_token;not null;uniqueIndex"`
	SuggestedValueCents *int       `json:"suggested_value_cents"  gorm:"column:suggested_value_cents"`
	ExchangeDate        *time.Time `json:"exchange_date"          gorm:"column:exchange_date;type:date"`
	CreatedAt           time.Time  `json:"created_at"             gorm:"column:created_at;not null"`
}

// NewGroupParams é o que a tela de criar o grupo informa. Os dois últimos são
// ponteiros porque "não informado" não é a mesma coisa que zero: nulo é o
// "Livre" do valor e o grupo sem dia marcado.
type NewGroupParams struct {
	Name                string
	SuggestedValueCents *int
	ExchangeDate        *time.Time
}

// NewGroup monta um grupo novo: id, link_token aleatório e horário de criação.
// O nome chega como vai para o banco — aparar e recusar vazio é do usecase,
// e recusar valor negativo também.
func NewGroup(params NewGroupParams) (Group, error) {
	token, err := randomToken(linkTokenBytes)
	if err != nil {
		return Group{}, err
	}

	return Group{
		ID:                  uuid.New(),
		Name:                params.Name,
		LinkToken:           token,
		SuggestedValueCents: params.SuggestedValueCents,
		ExchangeDate:        truncateToDay(params.ExchangeDate),
		CreatedAt:           time.Now().UTC(),
	}, nil
}

// truncateToDay joga fora o horário do dia da troca. A coluna é DATE: uma
// data com horário voltaria do banco como meia-noite, e conforme o fuso isso
// vira o dia anterior. Guardar só o dia, em UTC, evita esse deslize.
func truncateToDay(date *time.Time) *time.Time {
	if date == nil {
		return nil
	}

	day := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	return &day
}

// TableName fixa o modelo na tabela groups.
func (Group) TableName() string { return "groups" }
