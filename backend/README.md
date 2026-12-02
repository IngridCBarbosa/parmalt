# parmalt — backend do amigo secreto

API HTTP em Go. Hoje usa só a biblioteca padrão (sem dependências externas) e
roda igual em Windows e Linux. O banco é PostgreSQL 13+.

## Estrutura

```
backend/
├── main.go                      # ponto de entrada: chama app.Run()
├── app/
│   ├── config.go                # configuração via .env / variáveis de ambiente
│   ├── server.go                # servidor HTTP + encerramento controlado
│   ├── router.go                # rotas, handlers e log de requisições
│   └── response.go              # helpers de resposta JSON
├── migrations/
│   └── 001_schema.sql           # grupos, participantes e a view pública
├── Makefile                     # atalhos no Linux/macOS
├── make.ps1                     # os mesmos atalhos no Windows
└── .env.example                 # copie para .env
```

## Como rodar

```bash
cd backend
cp .env.example .env     # Windows: copy .env.example .env
go run .
```

Atalhos: `make run` / `make build` / `make test` no Linux, e
`.\make.ps1 run` / `.\make.ps1 build` / `.\make.ps1 test` no Windows.
O binário compilado vai para `bin/`.

## Endpoints

| Método | Rota                                | Situação         | Descrição                                               |
| ------ | ----------------------------------- | ---------------- | ------------------------------------------------------- |
| GET    | `/health`                           | pronto           | status do serviço                                       |
| POST   | `/api/v1/grupos`                    | a implementar    | cria o grupo + participantes, devolve o `token_link`     |
| GET    | `/api/v1/grupos/{token}`            | a implementar    | nome do grupo e a lista pública de participantes         |
| POST   | `/api/v1/grupos/{token}/sortear`    | a implementar    | sorteia para um participante e devolve o amigo           |
| GET    | `/api/v1/grupos/{token}/resultado`  | a implementar    | mostra o resultado de novo, só com o token do navegador  |

## Regras que o banco não garante

- Mínimo de 3 participantes na criação.
- `trim` nos nomes antes de salvar.
- Sorteio dentro de uma transação, com `SELECT ... FROM grupos WHERE id = $1 FOR UPDATE`.
- Regra da penúltima pessoa: quando só faltam duas pessoas sortearem e o nome
  da outra ainda está nas opções, quem clica tira ela, sem sorteio.
- Nenhuma resposta pode expor `amigo_id` fora do endpoint de sortear/resultado,
  nem na criação do grupo.

## Próximos passos

1. Subir o Postgres e aplicar `migrations/001_schema.sql`.
2. Driver no `go.mod` (`pgx/v5`) e a conexão lendo `DATABASE_URL`.
3. Repositório em Go e as consultas do sorteio, com a trava e a regra da
   penúltima pessoa, com teste.
