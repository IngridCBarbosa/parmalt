package main

import (
	"log"
	"os"

	"github.com/parmalt/backend/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Printf("failed to run the application: %v", err)
		os.Exit(1)
	}
}
