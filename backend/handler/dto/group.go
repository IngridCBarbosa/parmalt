// Package dto tem os corpos de requisição e resposta da API e a conversão
// entre eles e as entidades. Regra de negócio é do usecase.
package dto

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/parmalt/backend/entity"
)

// CreateGroupRequest é o corpo esperado em POST /api/v1/groups.
type CreateGroupRequest struct {
	Name         string   `json:"name"`
	Participants []string `json:"participants"`
}

// ToEntities apara os espaços e pede ao entity o grupo e os participantes.
// Nome vazio e nome repetido passam daqui de propósito: recusar é do usecase.
func (r CreateGroupRequest) ToEntities() (entity.Group, []entity.Participant, error) {
	group, err := entity.NewGroup(strings.TrimSpace(r.Name))
	if err != nil {
		return entity.Group{}, nil, err
	}

	names := make([]string, 0, len(r.Participants))
	for _, name := range r.Participants {
		names = append(names, strings.TrimSpace(name))
	}

	return group, entity.NewParticipants(group, names), nil
}

// Participant é o que se devolve de cada participante na criação: id e nome,
// só. Quem tirou quem não existe nesse momento, e nunca sai por aqui.
type Participant struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// CreateGroupResponse é o grupo recém-criado, com o link de participar.
type CreateGroupResponse struct {
	ID           uuid.UUID     `json:"id"`
	Name         string        `json:"name"`
	LinkToken    string        `json:"link_token"`
	CreatedAt    time.Time     `json:"created_at"`
	Participants []Participant `json:"participants"`
}

// NewCreateGroupResponse copia das entidades só o que pode sair na resposta.
func NewCreateGroupResponse(group entity.Group, participants []entity.Participant) CreateGroupResponse {
	people := make([]Participant, 0, len(participants))
	for _, p := range participants {
		people = append(people, Participant{ID: p.ID, Name: p.Name})
	}

	return CreateGroupResponse{
		ID:           group.ID,
		Name:         group.Name,
		LinkToken:    group.LinkToken,
		CreatedAt:    group.CreatedAt,
		Participants: people,
	}
}

// PublicParticipant é o que a tela de participar vê de cada pessoa: o nome
// para escolher e se ela já sorteou. Nunca quem ela tirou.
type PublicParticipant struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	HasDrawn bool      `json:"has_drawn"`
}

// GroupResponse é o grupo aberto pelo link: nome e a lista de participantes.
// Sem id e sem link_token — quem abriu a tela já tem o link.
type GroupResponse struct {
	Name         string              `json:"name"`
	Participants []PublicParticipant `json:"participants"`
}

// NewGroupResponse copia da view só o que pode sair na resposta.
func NewGroupResponse(group entity.Group, participants []entity.PublicParticipant) GroupResponse {
	people := make([]PublicParticipant, 0, len(participants))
	for _, p := range participants {
		people = append(people, PublicParticipant{
			ID:       p.ID,
			Name:     p.Name,
			HasDrawn: p.HasDrawn,
		})
	}

	return GroupResponse{Name: group.Name, Participants: people}
}

// DrawRequest é o corpo esperado em POST /api/v1/groups/{token}/draw: quem
// clicou em sortear. O id vem da lista que a tela de participar mostrou.
type DrawRequest struct {
	ParticipantID uuid.UUID `json:"participant_id"`
}

// DrawResponse é o resultado do sorteio: o amigo tirado e o token para rever
// o resultado depois. É a única resposta da API que diz quem alguém tirou, e
// o token aparece uma só vez — perdido, não tem como recuperar.
type DrawResponse struct {
	Friend      Participant `json:"friend"`
	ResultToken string      `json:"result_token"`
}

// NewDrawResponse copia do amigo sorteado só o que pode sair na resposta.
func NewDrawResponse(friend entity.Participant, resultToken string) DrawResponse {
	return DrawResponse{
		Friend:      Participant{ID: friend.ID, Name: friend.Name},
		ResultToken: resultToken,
	}
}

// ResultResponse é o resultado revisto: quem sorteou e o amigo que ela tirou.
// É a outra resposta que diz quem tirou quem, e só sai para quem apresenta o
// token do sorteio.
type ResultResponse struct {
	Participant Participant `json:"participant"`
	Friend      Participant `json:"friend"`
}

// NewResultResponse copia das entidades só o que pode sair na resposta: nem o
// token guardado, nem o horário do sorteio.
func NewResultResponse(drawer, friend entity.Participant) ResultResponse {
	return ResultResponse{
		Participant: Participant{ID: drawer.ID, Name: drawer.Name},
		Friend:      Participant{ID: friend.ID, Name: friend.Name},
	}
}
