package app

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/parmalt/backend/handler"
	"github.com/parmalt/backend/usecase"
)

// NewRouter registra as rotas da API do amigo secreto.
//
// Fluxo:
//  1. Criar: POST /api/v1/groups devolve o link_token do grupo.
//  2. Participar: com o token na URL, a pessoa vê a lista de nomes,
//     escolhe o seu e clica em sortear.
func NewRouter(
	logger *slog.Logger,
	createGroup *usecase.CreateGroup,
	getGroup *usecase.GetGroup,
	drawFriend *usecase.DrawFriend,
	getResult *usecase.GetResult,
) http.Handler {
	router := chi.NewRouter()

	router.Use(requestLogger(logger))

	router.Get("/health", handler.Health)

	router.Route("/api/v1/groups", func(r chi.Router) {
		// Criação do grupo: recebe o nome do amigo secreto e os participantes
		// (mínimo 3). Devolve o link_token — nunca os pares.
		r.Post("/", handler.CreateGroup(createGroup))

		// Tela de participar: nome do grupo e a lista pública de participantes
		// (name + has_drawn), a partir da view public_participants.
		r.Get("/{token}", handler.GetGroup(getGroup))

		// Clique em "sortear": transação com SELECT ... FOR UPDATE no grupo,
		// regra da penúltima pessoa, grava friend_id/drawn_at/token_hash
		// e devolve o amigo + o token que o navegador guarda.
		r.Post("/{token}/draw", handler.DrawFriend(drawFriend))

		// Ver o resultado de novo: só com o token devolvido no sorteio, que
		// vem no header X-Result-Token.
		r.Get("/{token}/result", handler.GetResult(getResult))
	})

	return router
}

// requestLogger registra método, rota, status e duração de cada requisição.
func requestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(rec, r)

			logger.Info("request",
				"method", r.Method,
				"route", r.URL.Path,
				"status", rec.status,
				"duration", time.Since(start).String(),
			)
		})
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}
