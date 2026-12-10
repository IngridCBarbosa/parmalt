package usecase

import (
	"errors"
	"fmt"

	"github.com/parmalt/backend/persist"
)

// Erros das regras do grupo.
var (
	ErrNameRequired          = errors.New("usecase: the group name is required")
	ErrTooFewParticipants    = fmt.Errorf("usecase: the group needs at least %d participants", MinParticipants)
	ErrTooManyParticipants   = fmt.Errorf("usecase: the group accepts at most %d participants", MaxParticipants)
	ErrInvalidSuggestedValue = errors.New("usecase: the suggested value must be greater than zero")
	ErrParticipantNoName     = errors.New("usecase: participant without a name")
	ErrDuplicateParticipant  = errors.New("usecase: duplicate participant name")
	ErrTokenRequired         = errors.New("usecase: the link token is required")
	ErrGroupNotFound         = errors.New("usecase: group not found")
)

// Erros das regras do sorteio e de rever o resultado.
var (
	ErrParticipantRequired = errors.New("usecase: the participant id is required")
	ErrParticipantNotFound = errors.New("usecase: participant not found in this group")
	ErrAlreadyDrawn        = errors.New("usecase: this participant has already drawn")
	ErrNoFriendAvailable   = errors.New("usecase: no friend left to draw")
	ErrResultTokenRequired = errors.New("usecase: the result token is required")
	ErrResultNotFound      = errors.New("usecase: no draw matches this result token")
)

// translateError troca os erros do banco pelos erros da regra. Toda tradução
// de persist para usecase mora aqui: quem chama o repositório só devolve o
// erro, sem olhar de onde ele veio.
//
// O que não está aqui sobe como está, e o handler responde 500 com ele.
func translateError(err error) error {
	switch {
	case errors.Is(err, persist.ErrGroupNotFound):
		return ErrGroupNotFound

	// O índice do banco é a última linha de defesa contra nome repetido; a
	// validação da criação já pega o caso normal.
	case errors.Is(err, persist.ErrDuplicateParticipantName):
		return ErrDuplicateParticipant

	// O sorteio em dobro só chega aqui se passar pela trava do grupo: o
	// banco é a rede embaixo dela.
	case errors.Is(err, persist.ErrAlreadyDrawn):
		return ErrAlreadyDrawn

	default:
		return err
	}
}
