package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/parmalt/backend/usecase"
)

// Mensagens que não vêm de um erro de regra. As dos 500 dizem só o que
// falhou: detalhe interno não sai na resposta.
const (
	msgCreateFailed   = "could not create the group"
	msgLoadFailed     = "could not load the group"
	msgInvalidBody    = "invalid request body"
	msgNotImplemented = "route not implemented yet"
)

// translateError liga o erro de regra do usecase ao status e à mensagem que
// saem na resposta. O que não está aqui vira 500 com a mensagem informada.
//
// Toda tradução de erro da API mora aqui: os handlers só escolhem o fallback.
func translateError(err error, fallback string) (int, string) {
	switch {
	case errors.Is(err, usecase.ErrNameRequired):
		return http.StatusBadRequest, "the group name is required"
	case errors.Is(err, usecase.ErrTooFewParticipants):
		return http.StatusBadRequest, fmt.Sprintf("the group needs at least %d participants", usecase.MinParticipants)
	case errors.Is(err, usecase.ErrParticipantNoName):
		return http.StatusBadRequest, "a participant has no name"
	case errors.Is(err, usecase.ErrDuplicateParticipant):
		return http.StatusBadRequest, "duplicate participant name"
	case errors.Is(err, usecase.ErrTokenRequired):
		return http.StatusBadRequest, "the link token is required"

	// Link que não existe é 404 — e a mensagem não diz se o token é inválido
	// ou se o grupo foi apagado.
	case errors.Is(err, usecase.ErrGroupNotFound):
		return http.StatusNotFound, "group not found"

	default:
		return http.StatusInternalServerError, fallback
	}
}

// writeTranslatedError traduz o erro e já responde com ele.
func writeTranslatedError(w http.ResponseWriter, err error, fallback string) {
	status, message := translateError(err, fallback)
	writeError(w, status, message)
}
