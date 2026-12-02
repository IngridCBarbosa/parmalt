# Equivalente ao Makefile para Windows (PowerShell).
# Uso: .\make.ps1 <tarefa>
#   run | build | test | test-unit | test-integration | test-race | test-e2e
#   test-e2e-success | test-e2e-failure
#   vet | fmt | tidy | clean | run-docker | run-migration | stop-docker | psql
param(
    [ValidateSet('run', 'build', 'test', 'test-unit', 'test-integration', 'test-race',
        'test-e2e', 'test-e2e-success', 'test-e2e-failure', 'vet', 'fmt', 'tidy',
        'clean', 'run-docker', 'run-migration', 'stop-docker', 'psql')]
    [string]$Task = 'run'
)

$ErrorActionPreference = 'Stop'
$binary = 'parmalt-api.exe'
$dbUser = 'postgres'
$dbName = 'amigo_secreto'

# Cada pacote de teste de integracao sobe o proprio container (testcontainers),
# entao os pacotes rodam em paralelo entre si.
$parallel = if ($env:GOTEST_PARALLEL) { $env:GOTEST_PARALLEL } else { '4' }

$venom = if ($env:VENOM) { $env:VENOM } else { 'venom' }
$venomUrl = if ($env:VENOM_URL) { $env:VENOM_URL } else { 'http://localhost:8080' }
$venomSuccess = 'test/venom/success/'
$venomFailure = 'test/venom/failure/'
$coverage = 'coverage.out'

function Build-Api {
    if (-not (Test-Path 'bin')) { New-Item -ItemType Directory 'bin' | Out-Null }
    go build -o "bin/$binary" .
    if ($LASTEXITCODE -ne 0) { throw 'falha no build' }
    Write-Host "binario em bin\$binary"
}

switch ($Task) {
    # Compila e sobe a API.
    'run' {
        Build-Api
        & ".\bin\$binary"
    }

    'build' { Build-Api }

    # Roda tudo: testes unitarios (puros) + testes de integracao, e no fim
    # imprime a cobertura total. A cobertura mede so o codigo de producao:
    # db/fixtures e db/testdb sao codigo de teste, rodam sempre e inflariam
    # o total.
    'test' {
        $coverPkg = ((go list ./...) | Where-Object { $_ -notmatch '/db/(fixtures|testdb)$' }) -join ','

        go test -tags=integration -p $parallel -coverpkg="$coverPkg" "-coverprofile=$coverage" ./...
        if ($LASTEXITCODE -ne 0) { throw 'testes falharam' }

        Write-Host ''
        go tool cover "-func=$coverage" | Select-Object -Last 1
        Write-Host "detalhe por funcao: go tool cover -func=$coverage"
        Write-Host "relatorio em HTML:  go tool cover -html=$coverage"
    }

    # So os testes unitarios, sem Docker.
    'test-unit' { go test ./... }

    # So os testes de integracao (build tag integration). Precisa de Docker.
    'test-integration' { go test -tags=integration -p $parallel ./persist/... ./usecase/... }

    'test-race' { go test -race -tags=integration -p $parallel ./... }

    # Suites E2E em YAML (Venom) contra a API ja de pe.
    # Instale o Venom com: go install github.com/ovh/venom/cmd/venom@v1.3.0
    # O venom nao entra em subpasta: cada diretorio tem de ser passado.
    'test-e2e' {
        $runId = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()
        & $venom run --var="url=$venomUrl" --var="runId=$runId" $venomSuccess $venomFailure
        if ($LASTEXITCODE -ne 0) { throw 'venom falhou' }
    }

    # So os casos de sucesso.
    'test-e2e-success' {
        $runId = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()
        & $venom run --var="url=$venomUrl" --var="runId=$runId" $venomSuccess
        if ($LASTEXITCODE -ne 0) { throw 'venom falhou' }
    }

    # So os casos de falha.
    'test-e2e-failure' {
        $runId = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()
        & $venom run --var="url=$venomUrl" --var="runId=$runId" $venomFailure
        if ($LASTEXITCODE -ne 0) { throw 'venom falhou' }
    }

    'vet'   { go vet -tags=integration ./... }
    'fmt'   { gofmt -l -w . }
    'tidy'  { go mod tidy }
    'clean' {
        if (Test-Path 'bin') { Remove-Item -Recurse -Force 'bin' }
        if (Test-Path $coverage) { Remove-Item -Force $coverage }
        Get-ChildItem -Filter 'venom*.log' | Remove-Item -Force
    }

    # Sobe o Postgres em container e espera ele aceitar conexao.
    'run-docker' {
        docker compose up -d
        if ($LASTEXITCODE -ne 0) { throw 'falha ao subir o container' }

        Write-Host 'aguardando o banco aceitar conexao...'
        for ($i = 0; $i -lt 30; $i++) {
            docker compose exec -T db pg_isready -U $dbUser -d $dbName *> $null
            if ($LASTEXITCODE -eq 0) {
                Write-Host "banco pronto em localhost:5432 (db: $dbName)"
                return
            }
            Start-Sleep -Seconds 1
        }
        throw 'o banco nao respondeu a tempo'
    }

    # Aplica os arquivos de db/migrations/ em ordem, dentro do container.
    'run-migration' {
        $arquivos = Get-ChildItem -Path 'db/migrations' -Filter '*.sql' | Sort-Object Name
        if (-not $arquivos) { throw 'nenhum arquivo .sql em db/migrations/' }

        foreach ($arquivo in $arquivos) {
            Write-Host "aplicando $($arquivo.Name)"
            Get-Content $arquivo.FullName -Raw |
                docker compose exec -T db psql -v ON_ERROR_STOP=1 -U $dbUser -d $dbName
            if ($LASTEXITCODE -ne 0) { throw "falha em $($arquivo.Name)" }
        }
        Write-Host 'migrations aplicadas'
    }

    # Derruba o container (os dados ficam no volume pgdata).
    'stop-docker' { docker compose down }

    # Abre um psql no banco.
    'psql' { docker compose exec db psql -U $dbUser -d $dbName }
}
