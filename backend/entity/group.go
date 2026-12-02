// Package entity contém os modelos mapeados para as tabelas do banco
// (ver db/migrations/001_create_tables_groups_and_participants.sql).
package entity

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// linkTokenBytes é o tamanho do código aleatório que vai na URL de participar.
const linkTokenBytes = 16

// Group é um amigo secreto.
//
// LinkToken é o código aleatório que vai na URL de participar — nunca o ID.
// É gerado na aplicação com crypto/rand.
type Group struct {
	ID        uuid.UUID `json:"id"          gorm:"column:id;type:uuid;primaryKey"`
	Name      string    `json:"name"        gorm:"column:name;not null"`
	LinkToken string    `json:"link_token"  gorm:"column:link_token;not null;uniqueIndex"`
	CreatedAt time.Time `json:"created_at"  gorm:"column:created_at;not null"`
}

// NewGroup monta um grupo novo: id, link_token aleatório e horário de criação.
// O nome chega como vai para o banco — aparar e recusar vazio é do usecase.
func NewGroup(name string) (Group, error) {
	token, err := newLinkToken()
	if err != nil {
		return Group{}, err
	}

	return Group{
		ID:        uuid.New(),
		Name:      name,
		LinkToken: token,
		CreatedAt: time.Now().UTC(),
	}, nil
}

// newLinkToken gera o código aleatório que vai na URL de participar.
func newLinkToken() (string, error) {
	buf := make([]byte, linkTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("entity: generate link_token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// TableName fixa o modelo na tabela groups.
func (Group) TableName() string { return "groups" }
