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
	// RunMigrations aplica as migrations pendentes ao subir. Ligado por
	// padrão: é assim que o deploy leva o schema junto com o binário.
	RunMigrations bool
	// CORSOrigins são as origens que o navegador pode usar para chamar a
	// API. Vazio desliga o CORS, que é o certo enquanto não há frontend.
	CORSOrigins []string
}

// defaultDatabaseURL aponta para o Postgres do docker-compose.yml.
const defaultDatabaseURL = "postgres://postgres:postgres@localhost:5432/amigo_secreto?sslmode=disable"

// LoadConfig lê o arquivo .env (se existir) e depois as variáveis de ambiente.
// Variáveis já definidas no ambiente têm prioridade sobre o .env.
func LoadConfig() Config {
	loadEnvFile(".env")

	return Config{
		Port:          env("PORT", "8080"),
		Env:           env("APP_ENV", "development"),
		DatabaseURL:   env("DATABASE_URL", defaultDatabaseURL),
		ReadTimeout:   10 * time.Second,
		WriteTimeout:  10 * time.Second,
		RunMigrations: env("RUN_MIGRATIONS", "true") != "false",
		CORSOrigins:   origins(env("CORS_ORIGINS", "")),
	}
}

// origins quebra a lista separada por vírgula de CORS_ORIGINS.
func origins(value string) []string {
	var list []string
	for _, origin := range strings.Split(value, ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			list = append(list, origin)
		}
	}
	return list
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
