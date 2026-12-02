# Equivalente ao Makefile para Windows (PowerShell).
# Uso: .\make.ps1 run | build | test | tidy | clean | run-docker | run-migration | stop-docker | psql
param(
    [ValidateSet('run', 'build', 'test', 'tidy', 'clean', 'run-docker', 'run-migration', 'stop-docker', 'psql')]
    [string]$Task = 'run'
)

$ErrorActionPreference = 'Stop'
$binary = 'parmalt-api.exe'
$dbUser = 'postgres'
$dbName = 'amigo_secreto'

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
    'test'  { go test ./... }
    'tidy'  { go mod tidy }
    'clean' { if (Test-Path 'bin') { Remove-Item -Recurse -Force 'bin' } }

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

    # Aplica os arquivos de migrations/ em ordem, dentro do container.
    'run-migration' {
        $arquivos = Get-ChildItem -Path 'migrations' -Filter '*.sql' | Sort-Object Name
        if (-not $arquivos) { throw 'nenhum arquivo .sql em migrations/' }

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
