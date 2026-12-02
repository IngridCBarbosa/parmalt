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
│   └── 001_create_tables_groups_and_participants.sql
├── Makefile                     # atalhos no Linux/macOS
├── make.ps1                     # os mesmos atalhos no Windows
└── .env.example                 # copie para .env
```

## Como rodar

Linux/macOS usa `make <tarefa>`; Windows usa `.\make.ps1 <tarefa>`. As tarefas
são as mesmas nos dois:

| tarefa          | o que faz                                                  |
| --------------- | ---------------------------------------------------------- |
| `run-docker`    | sobe o Postgres em container e espera aceitar conexão       |
| `run-migration` | aplica os `.sql` de `migrations/` em ordem                  |
| `run`           | compila para `bin/` e sobe a API em http://localhost:8080   |
| `build`         | só compila para `bin/`                                      |
| `test`          | `go test ./...`                                             |
| `psql`          | abre um psql no banco                                       |
| `stop-docker`   | para o container (os dados ficam no volume `pgdata`)        |

Do zero, no Windows:

```powershell
cd backend
.\make.ps1 run-docker
.\make.ps1 run-migration
.\make.ps1 run
```

O Docker Desktop precisa estar aberto para as duas primeiras. O `.env` é
opcional — sem ele a API sobe na porta 8080.

`run-migration` não controla o que já foi aplicado: rodar duas vezes dá erro de
`already exists`. Para refazer do zero: `docker compose down -v` e repetir.

## Endpoints

| Método | Rota                                | Situação         | Descrição                                               |
| ------ | ----------------------------------- | ---------------- | ------------------------------------------------------- |
| GET    | `/health`                           | pronto           | status do serviço                                       |
| POST   | `/api/v1/grupos`                    | a implementar    | cria o grupo + participantes, devolve o `link_token`     |
| GET    | `/api/v1/grupos/{token}`            | a implementar    | nome do grupo e a lista pública de participantes         |
| POST   | `/api/v1/grupos/{token}/sortear`    | a implementar    | sorteia para um participante e devolve o amigo           |
| GET    | `/api/v1/grupos/{token}/resultado`  | a implementar    | mostra o resultado de novo, só com o token do navegador  |

## Regras que o banco não garante

- Mínimo de 3 participantes na criação.
- `trim` nos nomes antes de salvar.
- Sorteio dentro de uma transação, com `SELECT ... FROM groups WHERE id = $1 FOR UPDATE`.
- Regra da penúltima pessoa: quando só faltam duas pessoas sortearem e o nome
  da outra ainda está nas opções, quem clica tira ela, sem sorteio.
- Nenhuma resposta pode expor `friend_id` fora do endpoint de sortear/resultado,
  nem na criação do grupo.

## Próximos passos

1. Subir o Postgres e aplicar `migrations/001_create_tables_groups_and_participants.sql`.
2. Driver no `go.mod` (`pgx/v5`) e a conexão lendo `DATABASE_URL`.
3. Repositório em Go e as consultas do sorteio, com a trava e a regra da
   penúltima pessoa, com teste.
