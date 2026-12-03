| `test-e2e`         | suítes venom (sucesso + falha) contra a API de pé                  |
| `test-e2e-success` | só as suítes de `test/venom/success/`                              |
| `test-e2e-failure` | só as suítes de `test/venom/failure/`                              || GET    | `/api/v1/groups/{token}`         | pronto        | nome do grupo e a lista pública de participantes         |# parmalt — backend do amigo secreto

API HTTP em Go com chi, gorm e PostgreSQL 13+. Roda em Windows e Linux.

## Estrutura

Cada camada faz uma coisa só, e cada uma tem seus testes:

- **handler** fala HTTP: lê o corpo, chama o caso de uso, responde JSON.
- **handler/dto** converte: corpo da requisição → entidades, entidades →
  resposta. Apara espaços; não julga o conteúdo.
- **entity** monta os modelos (`NewGroup`, `NewParticipants`): id, `link_token`
  aleatório e horário de criação.
- **usecase** só tem regra de negócio: valida e manda gravar na transação.
- **persist** grava e lê, um repositório por entidade.

```
backend/
├── main.go                # ponto de entrada: chama app.Run()
├── app/                   # fiação: config, servidor HTTP e rotas
│   ├── config.go          # .env / variáveis de ambiente
│   ├── server.go          # abre o banco, monta as camadas, sobe o servidor
│   └── router.go          # rotas (chi) e log de requisições
├── handler/               # HTTP: lê o corpo, chama o usecase, responde JSON
│   ├── group.go           # CreateGroup, GetGroup e DrawFriend
│   ├── errors.go          # toda tradução de erro em status + mensagem
│   ├── group_test.go      # unitário, com repositório falso (sem Docker)
│   ├── setup_test.go      # falsos dos repositórios e montagem dos handlers
│   ├── health.go
│   ├── response.go
│   └── dto/               # corpos da API e conversão de/para entidades
│       ├── group.go
│       ├── error.go
│       └── group_test.go  # unitário
├── entity/                # modelos das tabelas e construção deles
│   ├── group.go           # Group + NewGroup (id, link_token, created_at)
│   ├── participant.go     # Participant + NewParticipants + Draw
│   ├── token.go           # os códigos aleatórios: link e resultado
│   ├── group_test.go          # unitário
│   └── participant_test.go    # unitário
├── usecase/               # só regra de negócio
│   ├── group.go           # Create, ByLinkToken e Draw (regras do sorteio)
│   ├── repository.go      # uma interface por repositório, não por função
│   ├── group_test.go      # integração (testcontainers)
│   ├── setup_test.go      # monta o caso de uso e lê o banco
│   └── main_test.go
├── persist/               # banco: um repositório por entidade
│   ├── repository.go      # base comum: conn(ctx) devolve transação ou conexão
│   ├── group.go           # Create, FindByLinkToken e LockByLinkToken
│   ├── participant.go     # Create, as duas listas e SaveDraw
│   ├── errors.go          # traduz erro do Postgres em erro do pacote
│   ├── group_test.go          # integração (testcontainers)
│   ├── participant_test.go
│   ├── transaction_test.go    # os dois repositórios na mesma transação
│   ├── setup_test.go      # repositórios e consultas de conferência
│   └── main_test.go
├── db/                    # tudo que é banco de dados
│   ├── migrations/        # schema em SQL
│   ├── db.go              # conexão (gorm)
│   ├── transaction.go     # Manager: roda vários repositórios numa transação
│   ├── fixtures/          # dados de teste, usados pelos testes de cada camada
│   └── testdb/            # sobe o Postgres dos testes de integração
├── test/
│   ├── venom/             # suítes E2E em YAML, contra a API de pé
│   │   ├── success/       # casos de sucesso, uma suíte por rota
│   │   └── failure/       # casos de falha, uma suíte por rota
│   └── insomnia/          # coleção das rotas, para importar no Insomnia
├── Makefile               # atalhos no Linux/macOS
└── make.ps1               # os mesmos atalhos no Windows
```

## Tarefas

Linux/macOS usa `make <tarefa>`; Windows usa `.\make.ps1 <tarefa>`.

| tarefa             | o que faz                                                       |
| ------------------ | --------------------------------------------------------------- |
| `run-docker`       | sobe o Postgres em container e espera aceitar conexão             |
| `run-migration`    | aplica os `.sql` de `db/migrations/` em ordem                        |
| `run`              | compila para `bin/` e sobe a API em http://localhost:8080         |
| `build`            | só compila                                                        |
| `test-unit`        | testes unitários, sem Docker                                      |
| `test-integration` | testes de `persist/` e `usecase/` com testcontainers              |
| `test`             | unitários + integração, e imprime a cobertura total               |
| `test-race`        | o mesmo, com o detector de corrida                                |
| `test-e2e`         | suítes venom, sucesso + falha, contra a API de pé                 |
| `test-e2e-success` | só as suítes de `test/venom/success/`                             |
| `test-e2e-failure` | só as suítes de `test/venom/failure/`                             |
| `vet` / `fmt`      | `go vet` (com a tag integration) e `gofmt -l -w .`                |
| `psql`             | abre um psql no banco                                             |
| `stop-docker`      | para o container (os dados ficam no volume `pgdata`)              |

Do zero, no Windows:

```powershell
cd backend
.\make.ps1 run-docker
.\make.ps1 run-migration
.\make.ps1 run
```

O Docker Desktop precisa estar aberto para as duas primeiras. O `.env` é
opcional — sem ele valem os padrões de `.env.example`.

`run-migration` não controla o que já foi aplicado: rodar duas vezes dá erro de
`already exists`. Para refazer do zero: `docker compose down -v` e repetir.

## Testes

- **Unitário** (`handler/`, `handler/dto/`, `entity/`): usa `httptest` e um
  repositório falso. Não precisa de Docker nem de banco.
- **Integração** (`persist/`, `usecase/`): marcado com `//go:build integration`.
  Cada pacote sobe o próprio Postgres via testcontainers-go e aplica as
  migrations reais. Precisa de Docker.
- **E2E** (`test/venom/`): YAML do [Venom](https://github.com/ovh/venom) contra
  a API já rodando, separado em `success/` e `failure/` — uma suíte por rota em
  cada. Instale com `go install github.com/ovh/venom/cmd/venom@v1.3.0`, suba a
  API e rode `make test-e2e` (ou `test-e2e-success` / `test-e2e-failure`).
  O venom não entra em subpasta, então as tarefas passam os dois diretórios.

Convenções: um arquivo de teste por entidade (`group_test.go`), uma função de
teste por operação, com os casos numa tabela e um `for` no fim; a descrição de
cada caso começa com `Should...`. O arranjo mora no `setup_test.go` do pacote;
quando um caso precisa de preparo ou de conferência própria, ele leva a função
no próprio caso (`arrange`, `validateFn`). No venom, cada rota tem uma suíte em
`success/` e outra em `failure/`. Todo texto que a máquina produz — descrição
de teste, log, erro e mensagem da API — vai em inglês; comentário é o único
texto em português.

Cuidado com `{{.result...}}` nas asserções do venom: dentro do mesmo passo ele
não é interpolado e a asserção passa à toa. Capture em `vars` e use no passo
seguinte.

## Endpoints

| Método | Rota                             | Situação      | Descrição                                               |
| ------ | -------------------------------- | ------------- | ------------------------------------------------------- |
| GET    | `/health`                        | pronto        | status do serviço                                       |
| POST   | `/api/v1/groups`                 | pronto        | cria o grupo + participantes, devolve o `link_token`     |
| GET    | `/api/v1/groups/{token}`         | pronto        | nome do grupo e a lista pública de participantes         |
| POST   | `/api/v1/groups/{token}/draw`    | pronto        | sorteia para um participante e devolve o amigo           |
| GET    | `/api/v1/groups/{token}/result`  | a implementar | mostra o resultado de novo, só com o token do navegador  |

Para clicar nas rotas em vez de montar `curl`: importe
`test/insomnia/parmalt.json` no Insomnia (Import → From File). As requisições
usam `{{ base_url }}`, `{{ token }}` e `{{ participant_id }}` do ambiente da
coleção: crie o grupo, cole o `link_token` em `token` e um id da lista em
`participant_id`.

### POST /api/v1/groups

```bash
curl -X POST http://localhost:8080/api/v1/groups \
  -H "Content-Type: application/json" \
  -d '{"name":"Natal 2026","participants":["Ana","Bia","Caio"]}'
```

```json
{
  "id": "8cf90e30-a2b8-4c0b-9fd4-921ab3444df3",
  "name": "Natal 2026",
  "link_token": "u0h_5aTVxIbQc8xvjZBZXA",
  "created_at": "2026-12-02T14:50:32Z",
  "participants": [{ "id": "e428d843-...", "name": "Ana" }]
}
```

Devolve 400 com `{"error": "..."}` quando a entrada não presta. As mensagens,
como todo texto da API, são em inglês:

| caso                                 | `error`                                   |
| ------------------------------------ | ----------------------------------------- |
| corpo que não é JSON                 | `invalid request body`                    |
| nome do grupo vazio                  | `the group name is required`              |
| menos de 3 participantes             | `the group needs at least 3 participants` |
| participante sem nome                | `a participant has no name`               |
| nome repetido (ignorando maiúsculas) | `duplicate participant name`              |
| erro nosso, sem detalhe interno      | `could not create the group` (500)        |

### GET /api/v1/groups/{token}

A tela de participar. O `{token}` é o `link_token` devolvido na criação — o id
do grupo não abre nada.

```bash
curl http://localhost:8080/api/v1/groups/6Gckf9vO974rb39tfOqFMA
```

```json
{
  "name": "Natal 2026",
  "participants": [
    { "id": "d3a81099-...", "name": "Ana", "has_drawn": false },
    { "id": "4eb622d5-...", "name": "Bia", "has_drawn": true }
  ]
}
```

Vem da view `public_participants`, em ordem de nome. `has_drawn` diz se a
pessoa já clicou em sortear — quem ela tirou não sai por aqui, nem o id e o
`link_token` do grupo, que quem abriu a tela já tem.

| caso                            | `error`                        |
| ------------------------------- | ------------------------------ |
| link que não existe             | `group not found` (404)        |
| erro nosso, sem detalhe interno | `could not load the group` (500) |

### POST /api/v1/groups/{token}/draw

O clique em "sortear". O corpo diz quem clicou: o id vem da lista que a tela
de participar mostrou.

```bash
curl -X POST http://localhost:8080/api/v1/groups/6Gckf9vO974rb39tfOqFMA/draw \
  -H "Content-Type: application/json" \
  -d '{"participant_id":"d3a81099-7b1e-4a0e-9a9f-2c6c4f0d5e11"}'
```

```json
{
  "friend": { "id": "4eb622d5-...", "name": "Bia" },
  "result_token": "WEixAnVUC3veSZMkB7BB8E2u-136M4F9kIFsA-oYXLc"
}
```

É a única resposta da API que diz quem alguém tirou, e só para quem acabou de
sortear. O `result_token` sai daqui uma única vez — no banco fica só o sha256
dele — e é com ele que `GET .../result` vai rever o resultado depois. Perdido,
não há como recuperar.

O sorteio corre numa transação com a linha do grupo trancada
(`SELECT ... FOR UPDATE`), então dois cliques no mesmo amigo secreto entram em
fila e ninguém tira o mesmo nome. Quando faltam só duas pessoas sortearem e o
nome da outra ainda está na urna, é ela, sem sorteio: do contrário a última
ficaria com o próprio nome na mão.

| caso                                       | `error`                                      |
| ------------------------------------------ | -------------------------------------------- |
| corpo que não é JSON, ou id que não é uuid | `invalid request body` (400)                 |
| sem `participant_id`                       | `the participant id is required` (400)       |
| link que não existe                        | `group not found` (404)                      |
| id de participante de outro grupo          | `participant not found in this group` (404)  |
| pessoa que já sorteou                      | `this participant has already drawn` (409)   |
| não sobrou nome na urna                    | `no friend left to draw` (409)               |
| erro nosso, sem detalhe interno            | `could not draw a friend` (500)              |

## Regras que o banco não garante

- Mínimo de 3 participantes na criação. *(feito no usecase)*
- `trim` nos nomes antes de salvar. *(feito no usecase)*
- Sorteio dentro de uma transação, com a linha do grupo trancada por
  `SELECT ... FOR UPDATE`. *(feito no usecase, com persist.LockByLinkToken)*
- Regra da penúltima pessoa: quando só faltam duas pessoas sortearem e o nome
  da outra ainda está nas opções, quem clica tira ela, sem sorteio.
  *(feito no usecase)*
- Ninguém tira a si mesmo nem um nome que outra pessoa já tirou. *(feito no
  usecase; o banco ainda tem o CHECK `no_self_draw` e o unique de `friend_id`)*
- Nenhuma resposta pode expor `friend_id` fora do endpoint de sortear/resultado,
  nem na criação do grupo. *(feito no handler)*

## Próximos passos

1. `GET /api/v1/groups/{token}/result` — rever o resultado com o token do
   navegador, comparando o sha256 dele com o `token_hash` guardado.
