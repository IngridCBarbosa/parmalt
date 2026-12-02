package handler

import (
	"net/http"
	"time"
)

// Health responde o status do serviço.
func Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC(),
	})
}

// NotImplemented marca as rotas que ainda não foram escritas.
func NotImplemented(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "route not implemented yet")
}
