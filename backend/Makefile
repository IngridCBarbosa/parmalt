BINARY  := parmalt-api
DB_USER := postgres
DB_NAME := amigo_secreto

.PHONY: run build test tidy clean run-docker run-migration stop-docker psql

# Compila e sobe a API.
run: build
	./bin/$(BINARY)

build:
	go build -o bin/$(BINARY) .
	@echo "binario em bin/$(BINARY)"

test:
	go test ./...

tidy:
	go mod tidy

clean:
	rm -rf bin

# Sobe o Postgres em container e espera ele aceitar conexão.
run-docker:
	docker compose up -d
	@echo "aguardando o banco aceitar conexao..."
	@until docker compose exec -T db pg_isready -U $(DB_USER) -d $(DB_NAME) >/dev/null 2>&1; do sleep 1; done
	@echo "banco pronto em localhost:5432 (db: $(DB_NAME))"

# Aplica os arquivos de migrations/ em ordem, dentro do container.
run-migration:
	@for f in migrations/*.sql; do \
		echo "aplicando $$f"; \
		docker compose exec -T db psql -v ON_ERROR_STOP=1 -U $(DB_USER) -d $(DB_NAME) < "$$f" || exit 1; \
	done
	@echo "migrations aplicadas"

# Derruba o container (os dados ficam no volume pgdata).
stop-docker:
	docker compose down

# Abre um psql no banco.
psql:
	docker compose exec db psql -U $(DB_USER) -d $(DB_NAME)
