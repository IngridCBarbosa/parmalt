package dto

// Error é o corpo de toda resposta de erro da API.
type Error struct {
	Message string `json:"error"`
}
