// Package handler expõe os casos de uso como endpoints HTTP.
package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/parmalt/backend/handler/dto"
)

// writeJSON escreve uma resposta JSON com o status informado.
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if body == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("failed to write the JSON response: %v", err)
	}
}

// writeError padroniza as respostas de erro da API.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, dto.Error{Message: message})
}
