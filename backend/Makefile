BINARY  := parmalt-api
DB_USER := postgres
DB_NAME := amigo_secreto

.PHONY: run build test test-unit test-integration test-race test-e2e \
        test-e2e-success test-e2e-failure vet fmt \
        tidy clean run-docker run-migration stop-docker psql

# Compila e sobe a API.
run: build
	./bin/$(BINARY)

build:
	go build -o bin/$(BINARY) .
	@echo "binario em bin/$(BINARY)"

# Cada pacote com teste de integração sobe o próprio container via
# testcontainers-go, então os pacotes rodam em paralelo entre si (-p) e os
# testes de um mesmo pacote em paralelo dentro dele (t.Parallel). Precisa de
# Docker na máquina; não usa o docker-compose.yml para isso.
GOTEST_PARALLEL ?= 4

COVERAGE := coverage.out

# A cobertura mede só o código de produção: db/fixtures e db/testdb são
# código de teste, rodam sempre e inflariam o total.
COVERPKG = $(shell go list ./... | grep -v '/db/fixtures' | grep -v '/db/testdb' | tr '\n' ',' | sed 's/,$$//')

# Roda tudo: testes unitários (puros) + testes de integração, e no fim
# imprime a cobertura total.
test:
	go test -tags=integration -p $(GOTEST_PARALLEL) -coverpkg="$(COVERPKG)" -coverprofile=$(COVERAGE) ./...
	@echo ""
	@go tool cover -func=$(COVERAGE) | tail -1
	@echo "detalhe por função: go tool cover -func=$(COVERAGE)"
	@echo "relatório em HTML:  go tool cover -html=$(COVERAGE)"

# Só os testes unitários, sem Docker.
test-unit:
	go test ./...

# Só os testes de integração (build tag integration).
test-integration:
	go test -tags=integration -p $(GOTEST_PARALLEL) ./persist/... ./usecase/...

test-race:
	go test -race -tags=integration -p $(GOTEST_PARALLEL) ./...

# Suítes E2E em YAML (Venom) contra a API já de pé.
# Instale o Venom com: go install github.com/ovh/venom/cmd/venom@v1.3.0
VENOM ?= venom
VENOM_URL ?= http://localhost:8080

# O venom não entra em subpasta: cada diretório tem de ser passado.
VENOM_SUCCESS := test/venom/success/
VENOM_FAILURE := test/venom/failure/

test-e2e:
	$(VENOM) run \
		--var="url=$(VENOM_URL)" \
		--var="runId=$$(date +%s%N | cut -c1-13)" \
		$(VENOM_SUCCESS) $(VENOM_FAILURE)

# Só os casos de sucesso.
test-e2e-success:
	$(VENOM) run \
		--var="url=$(VENOM_URL)" \
		--var="runId=$$(date +%s%N | cut -c1-13)" \
		$(VENOM_SUCCESS)

# Só os casos de falha.
test-e2e-failure:
	$(VENOM) run \
		--var="url=$(VENOM_URL)" \
		--var="runId=$$(date +%s%N | cut -c1-13)" \
		$(VENOM_FAILURE)

vet:
	go vet -tags=integration ./...

fmt:
	gofmt -l -w .

tidy:
	go mod tidy

clean:
	rm -rf bin $(COVERAGE) venom*.log

# Sobe o Postgres em container e espera ele aceitar conexão.
run-docker:
	docker compose up -d
	@echo "aguardando o banco aceitar conexao..."
	@until docker compose exec -T db pg_isready -U $(DB_USER) -d $(DB_NAME) >/dev/null 2>&1; do sleep 1; done
	@echo "banco pronto em localhost:5432 (db: $(DB_NAME))"

# Aplica os arquivos de db/migrations/ em ordem, dentro do container.
run-migration:
	@for f in db/migrations/*.sql; do \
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
