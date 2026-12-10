// Package usecase contém as regras de negócio do amigo secreto.
package usecase

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"

	"github.com/google/uuid"

	"github.com/parmalt/backend/entity"
)

// MinParticipants é o mínimo para o sorteio fazer sentido. Com menos de 3,
// o único par possível é A↔B, que entrega quem tirou quem.
const MinParticipants = 3

// MaxParticipants é o teto do grupo, o mesmo da tela de criar. Serve para
// duas coisas: a lista de nomes continua dando para escolher no celular, e
// uma requisição não pode pedir um grupo de tamanho qualquer.
const MaxParticipants = 30

// CreateGroup cria um amigo secreto com seus participantes.
type CreateGroup struct {
	tx           UnitOfWork
	groups       GroupRepository
	participants ParticipantRepository
}

// NewCreateGroup constrói o caso de uso com a transação e os repositórios.
func NewCreateGroup(tx UnitOfWork, groups GroupRepository, participants ParticipantRepository) *CreateGroup {
	return &CreateGroup{
		tx:           tx,
		groups:       groups,
		participants: participants,
	}
}

// Create aplica as regras do amigo secreto e, passando por elas, grava o
// grupo com seus participantes. Quem monta os modelos é o entity; quem
// converte o corpo da requisição é o dto.
func (uc *CreateGroup) Create(ctx context.Context, group entity.Group, participants []entity.Participant) error {
	if err := validate(group, participants); err != nil {
		return err
	}
	return uc.save(ctx, group, participants)
}

// validate são as regras da criação: grupo com nome, gente suficiente e
// ninguém repetido nem sem nome.
func validate(group entity.Group, participants []entity.Participant) error {
	if strings.TrimSpace(group.Name) == "" {
		return ErrNameRequired
	}
	if len(participants) < MinParticipants {
		return ErrTooFewParticipants
	}
	if len(participants) > MaxParticipants {
		return ErrTooManyParticipants
	}
	// Valor nulo é o "Livre" da tela; informado, tem de ser dinheiro de
	// verdade. Zero e negativo o banco também recusa (CHECK), mas a regra é
	// daqui: o banco é a rede embaixo dela.
	if group.SuggestedValueCents != nil && *group.SuggestedValueCents <= 0 {
		return ErrInvalidSuggestedValue
	}

	seen := make(map[string]struct{}, len(participants))
	for _, p := range participants {
		name := strings.TrimSpace(p.Name)
		if name == "" {
			return ErrParticipantNoName
		}

		// Minúsculas porque é assim que o índice do banco compara.
		key := strings.ToLower(name)
		if _, repeated := seen[key]; repeated {
			return ErrDuplicateParticipant
		}
		seen[key] = struct{}{}
	}

	return nil
}

// save grava o grupo e os participantes na mesma transação: ou o amigo
// secreto inteiro entra no banco, ou nada entra.
func (uc *CreateGroup) save(ctx context.Context, group entity.Group, participants []entity.Participant) error {
	err := uc.tx.WithTransaction(ctx, func(ctx context.Context) error {
		if err := uc.groups.Create(ctx, group); err != nil {
			return err
		}
		return uc.participants.Create(ctx, participants)
	})

	return translateError(err)
}

// GetGroup abre um amigo secreto a partir do link de participar.
type GetGroup struct {
	groups       GroupRepository
	participants ParticipantRepository
}

// NewGetGroup constrói o caso de uso com os repositórios.
func NewGetGroup(groups GroupRepository, participants ParticipantRepository) *GetGroup {
	return &GetGroup{groups: groups, participants: participants}
}

// ByLinkToken devolve o grupo do link e sua lista pública de participantes.
// O link_token é a única chave: o id do grupo não abre nada.
func (uc *GetGroup) ByLinkToken(ctx context.Context, token string) (entity.Group, []entity.PublicParticipant, error) {
	if strings.TrimSpace(token) == "" {
		return entity.Group{}, nil, ErrTokenRequired
	}

	group, err := uc.groups.FindByLinkToken(ctx, token)
	if err != nil {
		return entity.Group{}, nil, translateError(err)
	}

	participants, err := uc.participants.ListPublicByGroup(ctx, group.ID)
	if err != nil {
		return entity.Group{}, nil, err
	}

	return group, participants, nil
}

// DrawFriend é o clique em "sortear": tira um nome para quem clicou.
type DrawFriend struct {
	tx           UnitOfWork
	groups       GroupRepository
	participants ParticipantRepository
}

// NewDrawFriend constrói o caso de uso com a transação e os repositórios.
func NewDrawFriend(tx UnitOfWork, groups GroupRepository, participants ParticipantRepository) *DrawFriend {
	return &DrawFriend{
		tx:           tx,
		groups:       groups,
		participants: participants,
	}
}

// Draw sorteia o amigo de quem clicou e devolve, junto com ele, o token que o
// navegador guarda para rever o resultado. Esse token sai daqui uma única
// vez: no banco fica só o hash dele.
//
// Tudo corre numa transação com a linha do grupo trancada, então dois cliques
// no mesmo amigo secreto entram em fila e ninguém tira o mesmo nome.
func (uc *DrawFriend) Draw(ctx context.Context, token string, participantID uuid.UUID) (entity.Participant, string, error) {
	if err := validateDraw(token, participantID); err != nil {
		return entity.Participant{}, "", err
	}

	var (
		friend      entity.Participant
		resultToken string
	)

	err := uc.tx.WithTransaction(ctx, func(ctx context.Context) error {
		var err error
		friend, resultToken, err = uc.lockAndDraw(ctx, token, participantID)
		return err
	})
	if err != nil {
		return entity.Participant{}, "", translateError(err)
	}

	return friend, resultToken, nil
}

// validateDraw são as regras de quem pode pedir um sorteio: sem link e sem
// pessoa não há o que sortear.
func validateDraw(token string, participantID uuid.UUID) error {
	if strings.TrimSpace(token) == "" {
		return ErrTokenRequired
	}
	if participantID == uuid.Nil {
		return ErrParticipantRequired
	}
	return nil
}

// lockAndDraw é o sorteio em si, já dentro da transação, em três passos: a
// lista do grupo trancado, quem clicou, e o sorteio gravado.
func (uc *DrawFriend) lockAndDraw(ctx context.Context, token string, participantID uuid.UUID) (entity.Participant, string, error) {
	people, err := uc.lockedParticipants(ctx, token)
	if err != nil {
		return entity.Participant{}, "", err
	}

	drawer, err := findDrawer(people, participantID)
	if err != nil {
		return entity.Participant{}, "", err
	}

	return uc.drawAndSave(ctx, people, drawer)
}

// lockedParticipants tranca o grupo do link e devolve a lista dele. A trava
// dura até o fim da transação: é ela que põe os sorteios do grupo em fila.
func (uc *DrawFriend) lockedParticipants(ctx context.Context, token string) ([]entity.Participant, error) {
	group, err := uc.groups.LockByLinkToken(ctx, token)
	if err != nil {
		return nil, err
	}
	return uc.participants.ListByGroup(ctx, group.ID)
}

// drawAndSave tira o nome, marca o sorteio em quem clicou e grava. Devolve o
// amigo e o token que o navegador guarda.
func (uc *DrawFriend) drawAndSave(ctx context.Context, people []entity.Participant, drawer entity.Participant) (entity.Participant, string, error) {
	friend, err := chooseFriend(people, drawer)
	if err != nil {
		return entity.Participant{}, "", err
	}

	// Quem monta o sorteio e gera o token é o entity.
	resultToken, err := drawer.Draw(friend)
	if err != nil {
		return entity.Participant{}, "", err
	}

	if err := uc.participants.SaveDraw(ctx, drawer); err != nil {
		return entity.Participant{}, "", err
	}

	return friend, resultToken, nil
}

// findDrawer acha quem clicou e diz se essa pessoa ainda pode sortear. Um id
// de outro grupo é o mesmo que um id que não existe.
func findDrawer(people []entity.Participant, id uuid.UUID) (entity.Participant, error) {
	drawer, found := findByID(people, id)
	if !found {
		return entity.Participant{}, ErrParticipantNotFound
	}
	if drawer.HasDrawn() {
		return entity.Participant{}, ErrAlreadyDrawn
	}
	return drawer, nil
}

// findByID acha uma pessoa na lista do grupo.
func findByID(people []entity.Participant, id uuid.UUID) (entity.Participant, bool) {
	for _, p := range people {
		if p.ID == id {
			return p, true
		}
	}
	return entity.Participant{}, false
}

// chooseFriend é a regra do sorteio: tira dos nomes que ninguém pegou ainda.
// Quando só faltam duas pessoas sortearem e a outra ainda está disponível,
// ela é a escolhida, sem sorteio — do contrário a última pessoa acabaria com
// o próprio nome na mão e o amigo secreto não fecharia.
func chooseFriend(people []entity.Participant, drawer entity.Participant) (entity.Participant, error) {
	available := availableFriends(people, drawer)
	if len(available) == 0 {
		return entity.Participant{}, ErrNoFriendAvailable
	}

	if friend, forced := penultimateFriend(people, drawer, available); forced {
		return friend, nil
	}

	return pickFriend(available)
}

// availableFriends são os nomes ainda na urna: ninguém os tirou, e o de quem
// está sorteando fica fora (ninguém tira a si mesmo).
func availableFriends(people []entity.Participant, drawer entity.Participant) []entity.Participant {
	taken := make(map[uuid.UUID]struct{}, len(people))
	for _, p := range people {
		if p.FriendID != nil {
			taken[*p.FriendID] = struct{}{}
		}
	}

	available := make([]entity.Participant, 0, len(people))
	for _, p := range people {
		if p.ID == drawer.ID {
			continue
		}
		if _, used := taken[p.ID]; used {
			continue
		}
		available = append(available, p)
	}

	return available
}

// penultimateFriend aplica a regra da penúltima pessoa: se faltam exatamente
// duas pessoas por sortear e o nome da outra está na urna, é ela, sem sorteio.
func penultimateFriend(people []entity.Participant, drawer entity.Participant, available []entity.Participant) (entity.Participant, bool) {
	pending := make([]entity.Participant, 0, 2)
	for _, p := range people {
		if !p.HasDrawn() {
			pending = append(pending, p)
		}
	}
	if len(pending) != 2 {
		return entity.Participant{}, false
	}

	other := pending[0]
	if other.ID == drawer.ID {
		other = pending[1]
	}

	for _, p := range available {
		if p.ID == other.ID {
			return other, true
		}
	}

	return entity.Participant{}, false
}

// pickFriend tira um nome da urna. É crypto/rand porque, com um sorteio
// previsível, dá para adivinhar quem alguém tirou.
func pickFriend(available []entity.Participant) (entity.Participant, error) {
	index, err := rand.Int(rand.Reader, big.NewInt(int64(len(available))))
	if err != nil {
		return entity.Participant{}, fmt.Errorf("usecase: pick a friend: %w", err)
	}
	return available[index.Int64()], nil
}

// GetResult mostra de novo o resultado de um sorteio, para quem tem o token.
type GetResult struct {
	groups       GroupRepository
	participants ParticipantRepository
}

// NewGetResult constrói o caso de uso com os repositórios.
func NewGetResult(groups GroupRepository, participants ParticipantRepository) *GetResult {
	return &GetResult{groups: groups, participants: participants}
}

// ByResultToken devolve quem sorteou e o amigo que ela tirou. O token do
// sorteio é a única chave: no banco existe só o sha256 dele, então nem quem
// tem o banco monta o token de volta, e quem perdeu o token perdeu o acesso
// ao resultado.
//
// Token que não casa com ninguém dá o mesmo erro de token de outro grupo, de
// propósito: a resposta não ajuda a descobrir o que existe.
func (uc *GetResult) ByResultToken(ctx context.Context, token, resultToken string) (entity.Participant, entity.Participant, error) {
	if err := validateResult(token, resultToken); err != nil {
		return entity.Participant{}, entity.Participant{}, err
	}

	group, err := uc.groups.FindByLinkToken(ctx, token)
	if err != nil {
		return entity.Participant{}, entity.Participant{}, translateError(err)
	}

	people, err := uc.participants.ListByGroup(ctx, group.ID)
	if err != nil {
		return entity.Participant{}, entity.Participant{}, err
	}

	return findResult(people, resultToken)
}

// validateResult são as regras de quem pode rever um resultado: sem o link e
// sem o token do sorteio não há o que mostrar.
func validateResult(token, resultToken string) error {
	if strings.TrimSpace(token) == "" {
		return ErrTokenRequired
	}
	if strings.TrimSpace(resultToken) == "" {
		return ErrResultTokenRequired
	}
	return nil
}

// findResult acha o sorteio feito com esse token e o amigo que saiu nele.
func findResult(people []entity.Participant, resultToken string) (entity.Participant, entity.Participant, error) {
	drawer, found := findByToken(people, resultToken)
	if !found {
		return entity.Participant{}, entity.Participant{}, ErrResultNotFound
	}

	friend, found := findByID(people, *drawer.FriendID)
	if !found {
		// A FK composta do banco não deixa o amigo ser de outro grupo: aqui
		// é dado quebrado, não entrada errada, então sobe como erro interno.
		return entity.Participant{}, entity.Participant{}, fmt.Errorf("usecase: friend %s is not in the group", *drawer.FriendID)
	}

	return drawer, friend, nil
}

// findByToken acha a pessoa cujo sorteio foi feito com esse token. Quem ainda
// não sorteou não casa com token nenhum.
func findByToken(people []entity.Participant, resultToken string) (entity.Participant, bool) {
	for _, p := range people {
		if p.MatchesToken(resultToken) {
			return p, true
		}
	}
	return entity.Participant{}, false
}
