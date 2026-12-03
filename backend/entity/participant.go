package entity

import (
	"crypto/hmac"
	"crypto/sha256"
	"time"

	"github.com/google/uuid"
)

// drawTokenBytes é o tamanho do token que o navegador guarda para rever o
// resultado. Maior que o do link porque ele é a senha de um resultado só.
const drawTokenBytes = 32

// Participant é uma pessoa dentro de um grupo.
//
// FriendID, DrawnAt e TokenHash são preenchidos juntos, no clique em
// "sortear", e ficam nulos até lá.
//
// FriendID e TokenHash estão marcados com json:"-" de propósito: quem tirou
// quem não pode vazar numa resposta por descuido. O resultado do sorteio é
// montado à parte, só nos endpoints de sortear e de rever o resultado.
type Participant struct {
	ID        uuid.UUID  `json:"id"                   gorm:"column:id;type:uuid;primaryKey"`
	GroupID   uuid.UUID  `json:"group_id"             gorm:"column:group_id;type:uuid;not null"`
	Name      string     `json:"name"                 gorm:"column:name;not null"`
	FriendID  *uuid.UUID `json:"-"                    gorm:"column:friend_id;type:uuid"`
	DrawnAt   *time.Time `json:"drawn_at,omitempty"   gorm:"column:drawn_at"`
	TokenHash []byte     `json:"-"                    gorm:"column:token_hash"`
	CreatedAt time.Time  `json:"created_at"           gorm:"column:created_at;not null"`
}

// NewParticipants monta um participante por nome, todos no mesmo grupo e com
// o mesmo horário de criação do grupo. Ninguém nasce com amigo sorteado.
func NewParticipants(group Group, names []string) []Participant {
	participants := make([]Participant, 0, len(names))
	for _, name := range names {
		participants = append(participants, Participant{
			ID:        uuid.New(),
			GroupID:   group.ID,
			Name:      name,
			CreatedAt: group.CreatedAt,
		})
	}
	return participants
}

// TableName fixa o modelo na tabela participants.
func (Participant) TableName() string { return "participants" }

// HasDrawn informa se a pessoa já clicou em sortear.
func (p Participant) HasDrawn() bool {
	return p.FriendID != nil
}

// Draw marca que a pessoa tirou friend e devolve o token que o navegador
// guarda para rever o resultado. Os três campos do sorteio são preenchidos
// juntos porque o banco não aceita um sem os outros (CHECK draw_complete).
//
// No banco fica só o sha256 do token: quem tem o banco não consegue montar o
// token de volta, e quem perdeu o token perdeu o acesso ao resultado.
// De quem pode sortear e de quem está disponível cuida o usecase.
func (p *Participant) Draw(friend Participant) (string, error) {
	token, err := randomToken(drawTokenBytes)
	if err != nil {
		return "", err
	}

	hash := sha256.Sum256([]byte(token))
	friendID := friend.ID
	now := time.Now().UTC()

	p.FriendID = &friendID
	p.DrawnAt = &now
	p.TokenHash = hash[:]

	return token, nil
}

// MatchesToken diz se esse é o token que a pessoa recebeu no sorteio. É o que
// deixa ela rever o resultado: no banco só existe o hash, então a conferência
// é refazer o hash e comparar.
//
// A comparação é em tempo constante (hmac.Equal): assim o tempo de resposta
// não conta quantos bytes do token o chutador acertou.
func (p Participant) MatchesToken(token string) bool {
	if !p.HasDrawn() || len(p.TokenHash) == 0 || token == "" {
		return false
	}

	hash := sha256.Sum256([]byte(token))
	return hmac.Equal(p.TokenHash, hash[:])
}

// PublicParticipant espelha a view public_participants: é tudo que a tela
// de participar pode ver de cada pessoa.
type PublicParticipant struct {
	ID       uuid.UUID `json:"id"         gorm:"column:id"`
	GroupID  uuid.UUID `json:"group_id"   gorm:"column:group_id"`
	Name     string    `json:"name"       gorm:"column:name"`
	HasDrawn bool      `json:"has_drawn"  gorm:"column:has_drawn"`
}

// TableName fixa o modelo na view public_participants.
func (PublicParticipant) TableName() string { return "public_participants" }
