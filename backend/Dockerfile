# Imagem da API do parmalt.
#
# Duas etapas:
#   1. builder: tem o Go e compila o binário.
#   2. final: não tem Go nem shell, só o binário. É essa que roda no Render e
#      que fica exposta na internet.
#
# GOARCH=amd64 porque é nisso que o servidor roda; sem fixar, uma máquina ARM
# geraria um binário que não sobe lá.

FROM golang:1.25-alpine AS builder

WORKDIR /src

# Copia só os arquivos de dependência primeiro: enquanto eles não mudam, o
# Docker reaproveita o download em cache e o build fica rápido.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 gera um binário estático, que roda em imagem sem libc.
# -trimpath tira os caminhos da máquina de build; -s -w tiram a tabela de
# símbolos e deixam o binário menor.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/parmalt-api .

# distroless static: só certificados raiz e fuso horário, sem shell e sem
# gerenciador de pacotes. Menos coisa na imagem, menos coisa para invadir.
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=builder /out/parmalt-api /app/parmalt-api

# nonroot (uid 65532) já vem da imagem base, mas deixamos explícito: o
# processo não roda como root.
USER nonroot:nonroot

# Porta que o servidor escuta. O Worker conversa com o container por ela.
EXPOSE 8080
ENV PORT=8080

ENTRYPOINT ["/app/parmalt-api"]
