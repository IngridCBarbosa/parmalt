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
	cfg Config,
	createGroup *usecase.CreateGroup,
	getGroup *usecase.GetGroup,
	drawFriend *usecase.DrawFriend,
	getResult *usecase.GetResult,
) http.Handler {
	router := chi.NewRouter()

	router.Use(requestLogger(logger))

	// Só vale quando CORS_ORIGINS está configurado: a API e o frontend ficam
	// em domínios diferentes, e o navegador bloqueia a chamada sem isso.
	if len(cfg.CORSOrigins) > 0 {
		router.Use(cors(cfg.CORSOrigins))
	}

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

// cors libera as origens configuradas e responde ao preflight do navegador.
// Origem que não está na lista não recebe header nenhum, e aí o próprio
// navegador barra a resposta.
//
// X-Result-Token entra nos headers permitidos porque é por ele que a tela de
// resultado manda o token do sorteio.
func cors(origins []string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(origins))
	for _, origin := range origins {
		allowed[origin] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if _, ok := allowed[origin]; !ok {
				next.ServeHTTP(w, r)
				return
			}

			header := w.Header()
			header.Set("Access-Control-Allow-Origin", origin)
			header.Add("Vary", "Origin")
			header.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			header.Set("Access-Control-Allow-Headers", "Content-Type, X-Result-Token")
			header.Set("Access-Control-Max-Age", "600")

			// O preflight para aqui: ele só pergunta o que é permitido.
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
