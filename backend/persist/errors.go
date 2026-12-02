package persist

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

// Erros que a camada de persistência traduz do banco para quem a chama.
var (
	// ErrDuplicateParticipantName sai do índice participants_name_unique:
	// dois nomes iguais (ignorando maiúsculas) no mesmo grupo.
	ErrDuplicateParticipantName = errors.New("persist: duplicate participant name in the group")

	// ErrDuplicateLinkToken sai do unique de groups.link_token. Só acontece
	// se o token aleatório colidir, o que é raríssimo.
	ErrDuplicateLinkToken = errors.New("persist: link_token already exists")

	// ErrNoParticipants é recusa da própria aplicação: grupo sem gente.
	ErrNoParticipants = errors.New("persist: no participants to store")

	// ErrGroupNotFound é não existir grupo com aquele link_token.
	ErrGroupNotFound = errors.New("persist: group not found")
)

// Nomes das constraints no banco, usados para saber qual regra foi violada.
const (
	constraintParticipantName = "participants_name_unique"
	constraintLinkToken       = "groups_link_token_key"
)

// uniqueViolationCode é o SQLSTATE que o PostgreSQL devolve em chave duplicada.
const uniqueViolationCode = "23505"

// translateError troca o erro do banco pelos erros do pacote. O que não for
// violação conhecida sai embrulhado com a operação que falhou.
func translateError(operation string, err error) error {
	if err == nil {
		return nil
	}

	switch constraint, ok := uniqueViolation(err); {
	case ok && constraint == constraintParticipantName:
		return ErrDuplicateParticipantName
	case ok && constraint == constraintLinkToken:
		return ErrDuplicateLinkToken
	}

	return fmt.Errorf("persist: %s: %w", operation, err)
}

// uniqueViolation informa se o erro é de chave duplicada e qual constraint falhou.
func uniqueViolation(err error) (string, bool) {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != uniqueViolationCode {
		return "", false
	}
	return pgErr.ConstraintName, true
}
