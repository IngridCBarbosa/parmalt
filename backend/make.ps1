# Equivalente ao Makefile para Windows (PowerShell).
# Uso: .\make.ps1 run | build | test | tidy | clean
param(
    [ValidateSet('run', 'build', 'test', 'tidy', 'clean')]
    [string]$Task = 'run'
)

$ErrorActionPreference = 'Stop'
$binary = 'parmalt-api.exe'

switch ($Task) {
    'run'   { go run . }
    'build' {
        if (-not (Test-Path 'bin')) { New-Item -ItemType Directory 'bin' | Out-Null }
        go build -o "bin/$binary" .
    }
    'test'  { go test ./... }
    'tidy'  { go mod tidy }
    'clean' { if (Test-Path 'bin') { Remove-Item -Recurse -Force 'bin' } }
}
