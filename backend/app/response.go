package app

import (
	"encoding/json"
	"log"
	"net/http"
)

// writeJSON escreve uma resposta JSON com o status informado.
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if body == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("falha ao escrever resposta JSON: %v", err)
	}
}

// writeError padroniza as respostas de erro da API.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
