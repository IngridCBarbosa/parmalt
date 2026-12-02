package entity

import "time"

// Participant é uma pessoa dentro de um grupo.
//
// FriendID, DrawnAt e TokenHash são preenchidos juntos, no clique em
// "sortear", e ficam nulos até lá.
//
// FriendID e TokenHash estão marcados com json:"-" de propósito: quem tirou
// quem não pode vazar numa resposta por descuido. O resultado do sorteio é
// montado à parte, só nos endpoints de sortear e de rever o resultado.
type Participant struct {
	ID        string     `json:"id"                   db:"id"`
	GroupID   string     `json:"group_id"             db:"group_id"`
	Name      string     `json:"name"                 db:"name"`
	FriendID  *string    `json:"-"                    db:"friend_id"`
	DrawnAt   *time.Time `json:"drawn_at,omitempty"   db:"drawn_at"`
	TokenHash []byte     `json:"-"                    db:"token_hash"`
	CreatedAt time.Time  `json:"created_at"           db:"created_at"`
}

// HasDrawn informa se a pessoa já clicou em sortear.
func (p Participant) HasDrawn() bool {
	return p.FriendID != nil
}

// PublicParticipant espelha a view public_participants: é tudo que a tela
// de participar pode ver de cada pessoa.
type PublicParticipant struct {
	ID       string `json:"id"         db:"id"`
	GroupID  string `json:"group_id"   db:"group_id"`
	Name     string `json:"name"       db:"name"`
	HasDrawn bool   `json:"has_drawn"  db:"has_drawn"`
}
