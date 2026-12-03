package entity

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

// randomToken gera um código aleatório para URL, com size bytes de entropia.
// É o que sustenta os dois tokens da aplicação: o link_token do grupo, que
// vai na URL de participar, e o token do sorteio, que o navegador guarda.
func randomToken(size int) (string, error) {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("entity: generate token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
