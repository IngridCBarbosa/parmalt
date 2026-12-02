package app

import (
	"bufio"
	"os"
	"strings"
	"time"
)

// Config guarda as configurações da API, lidas de variáveis de ambiente.
type Config struct {
	Port         string
	Env          string
	DatabaseURL  string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// defaultDatabaseURL aponta para o Postgres do docker-compose.yml.
const defaultDatabaseURL = "postgres://postgres:postgres@localhost:5432/amigo_secreto?sslmode=disable"

// LoadConfig lê o arquivo .env (se existir) e depois as variáveis de ambiente.
// Variáveis já definidas no ambiente têm prioridade sobre o .env.
func LoadConfig() Config {
	loadEnvFile(".env")

	return Config{
		Port:         env("PORT", "8080"),
		Env:          env("APP_ENV", "development"),
		DatabaseURL:  env("DATABASE_URL", defaultDatabaseURL),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// loadEnvFile carrega pares CHAVE=valor de um arquivo, ignorando comentários.
// A ausência do arquivo não é erro.
func loadEnvFile(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, value)
		}
	}
}
