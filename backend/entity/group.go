// Package entity contém as structs que espelham as tabelas do banco
// (ver migrations/001_create_tables_groups_and_participants.sql).
package entity

import "time"

// Group é um amigo secreto.
//
// LinkToken é o código aleatório que vai na URL de participar — nunca o ID.
// É gerado na aplicação com crypto/rand.
type Group struct {
	ID        string    `json:"id"          db:"id"`
	Name      string    `json:"name"        db:"name"`
	LinkToken string    `json:"link_token"  db:"link_token"`
	CreatedAt time.Time `json:"created_at"  db:"created_at"`
}
