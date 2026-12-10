package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/parmalt/backend/handler/dto"
	"github.com/parmalt/backend/usecase"
)

// Mensagens que não vêm de um erro de regra. As dos 500 dizem só o que
// falhou: detalhe interno não sai na resposta.
const (
	msgCreateFailed   = "could not create the group"
	msgLoadFailed     = "could not load the group"
	msgDrawFailed     = "could not draw a friend"
	msgResultFailed   = "could not load the result"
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
	case errors.Is(err, usecase.ErrTooManyParticipants):
		return http.StatusBadRequest, fmt.Sprintf("the group accepts at most %d participants", usecase.MaxParticipants)
	case errors.Is(err, usecase.ErrInvalidSuggestedValue):
		return http.StatusBadRequest, "the suggested value must be greater than zero"

	// Formato errado no corpo da requisição: a conversão do dto barrou antes
	// de chegar na regra.
	case errors.Is(err, dto.ErrInvalidExchangeDate):
		return http.StatusBadRequest, "the exchange date must be YYYY-MM-DD"
	case errors.Is(err, usecase.ErrParticipantNoName):
		return http.StatusBadRequest, "a participant has no name"
	case errors.Is(err, usecase.ErrDuplicateParticipant):
		return http.StatusBadRequest, "duplicate participant name"
	case errors.Is(err, usecase.ErrTokenRequired):
		return http.StatusBadRequest, "the link token is required"
	case errors.Is(err, usecase.ErrParticipantRequired):
		return http.StatusBadRequest, "the participant id is required"
	case errors.Is(err, usecase.ErrResultTokenRequired):
		return http.StatusBadRequest, "the result token is required"

	// Link que não existe é 404 — e a mensagem não diz se o token é inválido
	// ou se o grupo foi apagado. Id de participante de outro grupo cai aqui
	// também: a resposta não ajuda a descobrir ids alheios.
	case errors.Is(err, usecase.ErrGroupNotFound):
		return http.StatusNotFound, "group not found"
	case errors.Is(err, usecase.ErrParticipantNotFound):
		return http.StatusNotFound, "participant not found in this group"

	// Token do sorteio que não casa com ninguém: a mensagem não diz se o
	// token está errado ou se a pessoa ainda não sorteou.
	case errors.Is(err, usecase.ErrResultNotFound):
		return http.StatusNotFound, "result not found"

	// Estado que não bate com o pedido: a pessoa já sorteou, ou não sobrou
	// nome na urna. Tentar de novo com o mesmo pedido não muda nada.
	case errors.Is(err, usecase.ErrAlreadyDrawn):
		return http.StatusConflict, "this participant has already drawn"
	case errors.Is(err, usecase.ErrNoFriendAvailable):
		return http.StatusConflict, "no friend left to draw"

	default:
		return http.StatusInternalServerError, fallback
	}
}

// writeTranslatedError traduz o erro e já responde com ele.
func writeTranslatedError(w http.ResponseWriter, err error, fallback string) {
	status, message := translateError(err, fallback)
	writeError(w, status, message)
}
