package main

import (
	"log"
	"os"

	"github.com/parmalt/backend/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Printf("erro ao executar a aplicação: %v", err)
		os.Exit(1)
	}
}
