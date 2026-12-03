package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/parmalt/backend/handler/dto"
	"github.com/parmalt/backend/usecase"
)

// CreateGroup atende POST /api/v1/groups: cria o grupo e devolve 201 com o
// link_token. Recebe o caso de uso e devolve o handler que o chama.
func CreateGroup(createGroup *usecase.CreateGroup) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req dto.CreateGroupRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, msgInvalidBody)
			return
		}

		group, participants, err := req.ToEntities()
		if err != nil {
			writeTranslatedError(w, err, msgCreateFailed)
			return
		}

		if err := createGroup.Create(r.Context(), group, participants); err != nil {
			writeTranslatedError(w, err, msgCreateFailed)
			return
		}

		writeJSON(w, http.StatusCreated, dto.NewCreateGroupResponse(group, participants))
	}
}

// GetGroup atende GET /api/v1/groups/{token}: a tela de participar. Devolve o
// nome do grupo e a lista de participantes com quem já sorteou.
func GetGroup(getGroup *usecase.GetGroup) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		group, participants, err := getGroup.ByLinkToken(r.Context(), chi.URLParam(r, "token"))
		if err != nil {
			writeTranslatedError(w, err, msgLoadFailed)
			return
		}

		writeJSON(w, http.StatusOK, dto.NewGroupResponse(group, participants))
	}
}

// DrawFriend atende POST /api/v1/groups/{token}/draw: o clique em sortear.
// Devolve o amigo tirado e o token que o navegador guarda para rever o
// resultado. É a única rota em que quem tirou quem sai na resposta, e só
// para quem acabou de sortear.
func DrawFriend(drawFriend *usecase.DrawFriend) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req dto.DrawRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, msgInvalidBody)
			return
		}

		friend, resultToken, err := drawFriend.Draw(r.Context(), chi.URLParam(r, "token"), req.ParticipantID)
		if err != nil {
			writeTranslatedError(w, err, msgDrawFailed)
			return
		}

		writeJSON(w, http.StatusOK, dto.NewDrawResponse(friend, resultToken))
	}
}

// resultTokenHeader é por onde o navegador manda o token do sorteio. Vai em
// header, e não na URL, para não sobrar no histórico nem em log de acesso.
const resultTokenHeader = "X-Result-Token"

// GetResult atende GET /api/v1/groups/{token}/result: rever o resultado com o
// token que o sorteio devolveu. Sem o token certo não mostra nada.
func GetResult(getResult *usecase.GetResult) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		drawer, friend, err := getResult.ByResultToken(
			r.Context(),
			chi.URLParam(r, "token"),
			r.Header.Get(resultTokenHeader),
		)
		if err != nil {
			writeTranslatedError(w, err, msgResultFailed)
			return
		}

		writeJSON(w, http.StatusOK, dto.NewResultResponse(drawer, friend))
	}
}
