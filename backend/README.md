# parmalt — backend do amigo secreto

API HTTP em Go com chi, gorm e PostgreSQL 13+. Roda em Windows e Linux.

## Arquitetura

Camadas, com uma regra só: **a dependência aponta sempre para dentro**. O
handler conhece o caso de uso; o caso de uso conhece as entidades e as
*interfaces* dos repositórios; o persist implementa essas interfaces. O
caminho de volta não existe — o usecase não sabe que a entrada é HTTP nem que
o banco é Postgres.

```
requisição HTTP
     │
     ▼
  handler ──▶ dto ──▶ entity          (corpo → entidades, entidades → resposta)
     │
     ▼
  usecase ──▶ regra de negócio
     │
     ▼
  GroupRepository / ParticipantRepository / UnitOfWork   (interfaces)
     ▲
     │  implementa
  persist ──▶ gorm ──▶ PostgreSQL
```

O ganho prático: as regras do amigo secreto (mínimo de 3 pessoas, ninguém tira
a si mesmo, regra da penúltima pessoa) são testadas sem servidor HTTP, e os
handlers são testados sem banco nem Docker — é só trocar o repositório por um
falso, porque o usecase só conhece a interface.

### O que cada camada pode fazer

| camada        | faz                                               | não faz                               |
| ------------- | ------------------------------------------------- | ------------------------------------- |
| `app`         | fiação: config, banco, camadas e servidor         | regra de negócio, SQL                 |
| `handler`     | lê corpo e header, chama o usecase, responde JSON | decidir regra, falar com o banco      |
| `handler/dto` | corpos da API e conversão de/para entidades       | julgar conteúdo: recusar é do usecase |
| `entity`      | monta e guarda os modelos: id, tokens, sorteio    | ler ou gravar, conhecer HTTP          |
| `usecase`     | regra de negócio e a orquestração da transação    | montar struct, saber de JSON, ver SQL |
| `persist`     | grava e lê; traduz o erro do Postgres             | decidir regra                         |
| `db`          | conexão, transação e o banco dos testes           | conhecer as entidades                 |

### Como um pedido atravessa as camadas

O clique em "sortear", de cima a baixo:

1. `handler.DrawFriend` decodifica o corpo em `dto.DrawRequest` e pega o
   `{token}` da URL.
2. `usecase.DrawFriend.Draw` valida a entrada e abre **uma** transação.
3. Dentro dela, `persist.GroupRepository.LockByLinkToken` tranca a linha do
   grupo (`SELECT ... FOR UPDATE`) e `ListByGroup` lê os participantes.
4. O usecase aplica as regras: quem clicou existe e ainda não sorteou, quem
   está disponível, e a regra da penúltima pessoa.
5. `entity.Participant.Draw` marca o sorteio e gera o token do resultado;
   `persist.SaveDraw` grava os três campos juntos.
6. O handler devolve `dto.DrawResponse` — o amigo e o token, nada mais.

### As interfaces ficam com quem usa

`usecase/repository.go` declara o que os casos de uso precisam de fora: uma
interface por colaborador (`GroupRepository`, `ParticipantRepository`,
`UnitOfWork`), não uma por função. Quem implementa é o `persist`; nos testes de
handler, um falso em memória. É por isso que trocar gorm por outra coisa não
encosta no usecase.

A montagem acontece num lugar só, `app/server.go`: ele cria a conexão, os
repositórios, o gerenciador de transação e os casos de uso, e injeta tudo no
router. Nenhuma camada se constrói sozinha.

### Transação

`db.Manager.WithTransaction` roda uma função dentro de uma transação e deixa a
transação em curso no `context`. Todo repositório pega a conexão com
`conn(ctx)`, que devolve a transação se houver uma e a conexão normal se não
houver — o mesmo código funciona dentro e fora, e vários repositórios entram na
mesma transação sem saber um do outro. É o que mantém o grupo e seus
participantes atômicos na criação, e o que dá sentido à trava do sorteio.

### Erros

Cada camada fala o seu idioma, e a tradução mora num arquivo só por camada:

```
PostgreSQL (SQLSTATE 23505, nome da constraint)
   └─ persist/errors.go      → ErrDuplicateParticipantName, ErrGroupNotFound, ErrAlreadyDrawn...
        └─ usecase/errors.go → ErrDuplicateParticipant, ErrGroupNotFound, ErrAlreadyDrawn...
             └─ handler/errors.go → status HTTP + mensagem em inglês
```

O que não está mapeado sobe como está e o handler responde **500 com mensagem
genérica**: detalhe interno (DSN, senha, SQL) nunca entra na resposta.

### Segredos do amigo secreto

- `link_token` (16 bytes, `crypto/rand`) é o que vai na URL de participar. O id
  do grupo não abre nada — nem a tela, nem o sorteio, nem o resultado.
- `result_token` (32 bytes) sai **uma única vez**, na resposta do sorteio. No
  banco fica só o `sha256` dele, e a conferência (`entity.MatchesToken`) compara
  em tempo constante. Quem perde o token perde o acesso ao resultado.
- Nenhuma resposta diz quem tirou quem, com duas exceções: a do próprio sorteio
  e a de rever o resultado com o token na mão. A tela de participar lê a view
  `public_participants`, que não tem `friend_id` nem `token_hash`.

## Ferramentas

| ferramenta                   | para que serve aqui                                                     |
| ---------------------------- | ----------------------------------------------------------------------- |
| **Go 1.25**                  | linguagem da API; biblioteca padrão para HTTP, JSON, log e testes        |
| **chi v5**                   | roteador: parâmetro de rota (`{token}`), grupos de rota e middleware     |
| **gorm v1.31**               | ORM: insert, select e transação sem SQL escrito à mão                    |
| **gorm.io/driver/postgres**  | liga o gorm ao Postgres (usa o pgx por baixo)                            |
| **pgx v5**                   | driver; também é lido direto para saber qual constraint o banco recusou  |
| **PostgreSQL 16**            | banco (o schema roda em 13+); usa `gen_random_uuid()`, CHECK, FK composta e uma view   |
| **Docker Compose**           | sobe o Postgres de desenvolvimento (`run-docker`)                        |
| **testcontainers-go**        | nos testes de integração, cada pacote sobe o próprio Postgres descartável |
| **Venom**                    | testes E2E em YAML contra a API de pé, em `test/venom/`                  |
| **Insomnia**                 | coleção das rotas para clicar, em `test/insomnia/parmalt.json`           |
| **google/uuid**              | ids das tabelas, gerados na aplicação                                    |
| **Make / make.ps1**          | os mesmos atalhos nos dois sistemas: rodar, testar, migrar, limpar        |

Da biblioteca padrão, vale saber onde cada coisa entra: `net/http` e
`encoding/json` no handler; `log/slog` para o log estruturado e o desligamento
controlado com `signal.NotifyContext`; `crypto/rand` para os tokens e para o
sorteio (previsível seria chutável); `crypto/sha256` e `crypto/hmac` para
guardar e conferir o token do resultado; `context` para levar a transação e o
cancelamento; `testing` com `httptest` para os testes, e *build tags*
(`//go:build integration`) para separar o que precisa de Docker.

## Estrutura

O papel de cada camada está em [Arquitetura](#arquitetura); aqui é onde mora
cada coisa. Um arquivo por entidade, não por ação: o que é do grupo está em
`group.go` na camada que for.

```
backend/
├── main.go                # ponto de entrada: chama app.Run()
├── app/                   # fiação: config, servidor HTTP e rotas
│   ├── config.go          # .env / variáveis de ambiente
│   ├── server.go          # abre o banco, monta as camadas, sobe o servidor
│   └── router.go          # rotas (chi) e log de requisições
├── handler/               # HTTP: lê o corpo, chama o usecase, responde JSON
│   ├── group.go           # CreateGroup, GetGroup, DrawFriend e GetResult
│   ├── errors.go          # toda tradução de erro em status + mensagem
│   ├── group_test.go      # unitário, com repositório falso (sem Docker)
│   ├── setup_test.go      # falsos dos repositórios e montagem dos handlers
│   ├── health.go
│   ├── response.go
│   └── dto/               # corpos da API e conversão de/para entidades
│       ├── group.go       # requests e responses das quatro rotas
│       ├── error.go       # o {"error": "..."} de toda recusa
│       └── group_test.go  # unitário
├── entity/                # modelos das tabelas e construção deles
│   ├── group.go           # Group + NewGroup (id, link_token, created_at)
│   ├── participant.go     # Participant, NewParticipants, Draw, MatchesToken
│   ├── token.go           # os códigos aleatórios: link e resultado
│   ├── group_test.go          # unitário
│   └── participant_test.go    # unitário
├── usecase/               # só regra de negócio
│   ├── group.go           # Create, ByLinkToken, Draw e ByResultToken
│   ├── errors.go          # os erros das regras e a tradução do persist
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
seguinte — aí interpola. Quando uma asserção dessas falha, a mensagem mostra o
texto cru (`expected: {{.minhaVar}}`) mesmo tendo comparado o valor; é só o
jeito do venom imprimir, não é variável vazia.

## Endpoints

| Método | Rota                             | Situação      | Descrição                                               |
| ------ | -------------------------------- | ------------- | ------------------------------------------------------- |
| GET    | `/health`                        | pronto        | status do serviço                                       |
| POST   | `/api/v1/groups`                 | pronto        | cria o grupo + participantes, devolve o `link_token`     |
| GET    | `/api/v1/groups/{token}`         | pronto        | nome do grupo e a lista pública de participantes         |
| POST   | `/api/v1/groups/{token}/draw`    | pronto        | sorteia para um participante e devolve o amigo           |
| GET    | `/api/v1/groups/{token}/result`  | pronto        | mostra o resultado de novo, só com o token do sorteio    |

Para clicar nas rotas em vez de montar `curl`: importe
`test/insomnia/parmalt.json` no Insomnia (Import → From File). As quatro estão
na ordem de uso e leem `{{ base_url }}`, `{{ token }}`, `{{ participant_id }}` e
`{{ result_token }}` do ambiente da coleção — o fluxo é criar o grupo, colar o
`link_token` em `token`, um id da lista em `participant_id` e, depois do
sorteio, o `result_token` em `result_token`.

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

### GET /api/v1/groups/{token}/result

Rever o resultado depois. O token do sorteio vai no header
`X-Result-Token` — e não na URL, para não sobrar no histórico do navegador
nem em log de acesso.

```bash
curl http://localhost:8080/api/v1/groups/6Gckf9vO974rb39tfOqFMA/result \
  -H "X-Result-Token: s6F70ikZIrTYaCbkGskklStoTK4BkGIMgxIiJ43BIaM"
```

```json
{
  "participant": { "id": "16c0fbe4-...", "name": "Ana" },
  "friend": { "id": "2b24f140-...", "name": "Caio" }
}
```

A busca é dentro do grupo do link: o token do sorteio de outro grupo não abre
este. A conferência é refazer o `sha256` do token e comparar com o
`token_hash` guardado, em tempo constante — o banco não tem como devolver o
token, só reconhecê-lo.

| caso                                  | `error`                              |
| ------------------------------------- | ------------------------------------ |
| sem o header, ou com ele em branco    | `the result token is required` (400)  |
| token que não casa com nenhum sorteio | `result not found` (404)              |
| token de sorteio de outro grupo       | `result not found` (404)              |
| link que não existe                   | `group not found` (404)               |
| erro nosso, sem detalhe interno       | `could not load the result` (500)     |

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
- Só o token devolvido no sorteio mostra o resultado de novo; o banco guarda
  apenas o sha256 dele. *(feito no entity, conferido no usecase)*

## Próximos passos

As quatro rotas do fluxo estão prontas e cobertas por teste. O que falta não é
mais backend de amigo secreto:

1. O frontend em React, consumindo essas rotas — o `result_token` é o que ele
   guarda no navegador depois do sorteio.
2. Onde hospedar (nada decidido ainda) e, junto disso, o que o deploy precisa:
   controle de versão das migrations e CORS para o domínio do frontend.
