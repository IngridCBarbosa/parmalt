package app

import (
	"log/slog"
	"net/http"
	"time"
)

// NewRouter registra as rotas da API do amigo secreto.
//
// Fluxo:
//  1. Criar: POST /api/v1/grupos devolve o link_token do grupo.
//  2. Participar: com o token na URL, a pessoa vê a lista de nomes,
//     escolhe o seu e clica em sortear.
func NewRouter(logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handleHealth)

	// Criação do grupo: recebe o nome do amigo secreto e os participantes
	// (mínimo 3). Devolve o link_token — nunca os pares.
	mux.HandleFunc("POST /api/v1/grupos", naoImplementado)

	// Tela de participar: nome do grupo e a lista pública de participantes
	// (name + has_drawn), a partir da view public_participants.
	mux.HandleFunc("GET /api/v1/grupos/{token}", naoImplementado)

	// Clique em "sortear": transação com SELECT ... FOR UPDATE no grupo,
	// regra da penúltima pessoa, grava friend_id/drawn_at/token_hash
	// e devolve o amigo + o token que o navegador guarda.
	mux.HandleFunc("POST /api/v1/grupos/{token}/sortear", naoImplementado)

	// Ver o resultado de novo: só com o token devolvido no sorteio.
	mux.HandleFunc("GET /api/v1/grupos/{token}/resultado", naoImplementado)

	return requestLogger(logger, mux)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC(),
	})
}

// naoImplementado marca as rotas que ainda dependem do banco.
func naoImplementado(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "rota ainda não implementada")
}

// requestLogger registra método, rota, status e duração de cada requisição.
func requestLogger(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		logger.Info("requisição",
			"metodo", r.Method,
			"rota", r.URL.Path,
			"status", rec.status,
			"duracao", time.Since(start).String(),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}
