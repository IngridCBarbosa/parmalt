// Comando que aplica as migrations pendentes e sai.
//
// A API já aplica as migrations ao subir; este comando existe para aplicar
// no banco local sem subir o servidor, e para rodar o schema em um banco
// novo (Neon, Supabase) antes do primeiro deploy.
//
// Uso: go run ./cmd/migrate   (lê DATABASE_URL do ambiente ou do .env)
package main

import (
	"context"
	"log"
	"time"

	"github.com/parmalt/backend/app"
	"github.com/parmalt/backend/db"
)

func main() {
	cfg := app.LoadConfig()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	conn, err := db.New(ctx, db.Options{DSN: cfg.DatabaseURL})
	if err != nil {
		log.Fatalf("failed to connect to the database: %v", err)
	}
	defer func() {
		if err := db.Close(conn); err != nil {
			log.Printf("failed to close the database connection: %v", err)
		}
	}()

	applied, err := db.Migrate(ctx, conn)
	if err != nil {
		log.Fatalf("failed to apply the migrations: %v", err)
	}

	if len(applied) == 0 {
		log.Print("database schema is up to date")
		return
	}
	for _, name := range applied {
		log.Printf("applied %s", name)
	}
}
