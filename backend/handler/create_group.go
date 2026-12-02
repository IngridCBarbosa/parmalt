package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/parmalt/backend/handler/dto"
	"github.com/parmalt/backend/usecase"
)

// CreateGroup atende POST /api/v1/groups: cria o grupo e devolve 201 com o
// link_token. Recebe o caso de uso e devolve o handler que o chama.
func CreateGroup(createGroup *usecase.CreateGroup) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req dto.CreateGroupRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		group, participants, err := req.ToEntities()
		if err != nil {
			status, message := translateError(err)
			writeError(w, status, message)
			return
		}

		if err := createGroup.Execute(r.Context(), group, participants); err != nil {
			status, message := translateError(err)
			writeError(w, status, message)
			return
		}

		writeJSON(w, http.StatusCreated, dto.NewCreateGroupResponse(group, participants))
	}
}

// translateError transforma o erro do caso de uso em status HTTP e mensagem.
// Erro de regra vira 400; qualquer outra coisa é problema nosso, 500 — e aí
// a mensagem é genérica, para não vazar detalhe interno.
func translateError(err error) (int, string) {
	switch {
	case errors.Is(err, usecase.ErrNameRequired):
		return http.StatusBadRequest, "the group name is required"
	case errors.Is(err, usecase.ErrTooFewParticipants):
		return http.StatusBadRequest, fmt.Sprintf("the group needs at least %d participants", usecase.MinParticipants)
	case errors.Is(err, usecase.ErrParticipantNoName):
		return http.StatusBadRequest, "a participant has no name"
	case errors.Is(err, usecase.ErrDuplicateParticipant):
		return http.StatusBadRequest, "duplicate participant name"
	default:
		return http.StatusInternalServerError, "could not create the group"
	}
}
