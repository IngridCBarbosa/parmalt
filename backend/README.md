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
- `suggested_value_cents` e `exchange_date` são o combinado do presente, que
  todo mundo no grupo vê. O valor fica em **centavos, num inteiro** (R$ 50,00 =
  `5000`): dinheiro em float acumula erro de arredondamento. Nulo nos dois é o
  "Livre" da tela e o grupo que ainda não marcou o dia.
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
| **Docker**                   | empacota a API numa imagem (`Dockerfile`) para rodar igual em qualquer lugar |
| **Cloudflare Workers** | o endereço público da API: um Worker no plano gratuito recebe a requisição e repassa para o container |
| **Render**                   | onde o container Go roda (plano free); constrói o mesmo `Dockerfile`     |
| **wrangler**                 | CLI do Cloudflare: `wrangler dev` roda local, `wrangler deploy` publica o Worker |
| **GitHub Actions**           | pipeline: testa todo push e publica o que entra em `main`                 |
| **Neon / Supabase**          | Postgres gerenciado no deploy — o Cloudflare não tem banco relacional     |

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
│   ├── router.go          # rotas (chi), log de requisições e CORS
│   └── router_test.go     # unitário do CORS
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
│   ├── group.go           # Group + NewGroup (id, link_token, valor e data)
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
│   ├── migrations/        # schema em SQL, embutido no binário (go:embed)
│   ├── db.go              # conexão (gorm)
│   ├── migrate.go         # aplica as migrations pendentes, uma vez só
│   ├── transaction.go     # Manager: roda vários repositórios numa transação
│   ├── fixtures/          # dados de teste, usados pelos testes de cada camada
│   └── testdb/            # sobe o Postgres dos testes de integração
├── cmd/
│   └── migrate/           # aplica as migrations e sai, sem subir a API
├── test/
│   ├── venom/             # suítes E2E em YAML, contra a API de pé
│   │   ├── success/       # casos de sucesso, uma suíte por rota
│   │   └── failure/       # casos de falha, uma suíte por rota
│   └── insomnia/          # coleção das rotas, para importar no Insomnia
├── Dockerfile             # imagem da API: compila e deixa só o binário
├── .dockerignore          # o que não entra na imagem
├── wrangler.jsonc         # configuração do Worker no Cloudflare
├── worker/index.ts        # o Worker: recebe a requisição e repassa para a API
├── package.json           # dependências do wrangler (só para o deploy)
├── Makefile               # atalhos no Linux/macOS
└── make.ps1               # os mesmos atalhos no Windows
```

Fora de `backend/`, na raiz do repositório, ficam dois arquivos do deploy:
`.github/workflows/backend.yml` (a pipeline que testa e publica) e
`render.yaml` (o serviço que roda o container).

## Tarefas

Linux/macOS usa `make <tarefa>`; Windows usa `.\make.ps1 <tarefa>`.

| tarefa             | o que faz                                                       |
| ------------------ | --------------------------------------------------------------- |
| `run-docker`       | sobe o Postgres em container e espera aceitar conexão             |
| `run-migration`    | aplica as migrations pendentes e sai (não reaplica o que já rodou)   |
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
| `docker-build`     | constrói a imagem da API, a mesma que o Render constrói no deploy  |
| `worker-dev`       | sobe o Worker na máquina (`wrangler dev`)                          |
| `deploy`           | publica o Worker no Cloudflare (`wrangler deploy`)                 |

Do zero, no Windows:

```powershell
cd backend
.\make.ps1 run-docker
.\make.ps1 run-migration
.\make.ps1 run
```

O Docker Desktop precisa estar aberto para as duas primeiras. O `.env` é
opcional — sem ele valem os padrões de `.env.example`.

Na verdade `run-migration` é opcional: a API aplica as migrations pendentes
sozinha ao subir. O comando serve para preparar um banco sem subir o servidor —
por exemplo o banco de produção, antes do primeiro deploy.

Rodar duas vezes não dá erro: cada arquivo aplicado fica registrado na tabela
`schema_migrations` e não é reaplicado. Para começar do zero mesmo:
`docker compose down -v` e repetir.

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
  -d '{"name":"Natal 2026","participants":["Ana","Bia","Caio"],"suggested_value_cents":5000,"exchange_date":"2026-12-24"}'
```

```json
{
  "id": "8cf90e30-a2b8-4c0b-9fd4-921ab3444df3",
  "name": "Natal 2026",
  "link_token": "u0h_5aTVxIbQc8xvjZBZXA",
  "suggested_value_cents": 5000,
  "exchange_date": "2026-12-24",
  "created_at": "2026-12-02T14:50:32Z",
  "participants": [{ "id": "e428d843-...", "name": "Ana" }]
}
```

`suggested_value_cents` e `exchange_date` são **opcionais**: sem eles o grupo
fica com valor livre e sem dia marcado, e os dois voltam `null`. O valor vai
em centavos (R$ 50,00 = `5000`) e a data em `YYYY-MM-DD`.

Devolve 400 com `{"error": "..."}` quando a entrada não presta. As mensagens,
como todo texto da API, são em inglês:

| caso                                 | `error`                                   |
| ------------------------------------ | ----------------------------------------- |
| corpo que não é JSON                 | `invalid request body`                    |
| nome do grupo vazio                  | `the group name is required`              |
| menos de 3 participantes             | `the group needs at least 3 participants` |
| mais de 30 participantes             | `the group accepts at most 30 participants` |
| participante sem nome                | `a participant has no name`               |
| nome repetido (ignorando maiúsculas) | `duplicate participant name`              |
| valor sugerido zero ou negativo      | `the suggested value must be greater than zero` |
| data da troca fora do formato        | `the exchange date must be YYYY-MM-DD`    |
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
  "suggested_value_cents": 5000,
  "exchange_date": "2026-12-24",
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

## Variáveis de ambiente

Lidas do ambiente ou do `.env` (o ambiente ganha). Modelo em `.env.example`.

| variável         | padrão                      | para que serve                                                      |
| ---------------- | --------------------------- | ------------------------------------------------------------------- |
| `PORT`           | `8080`                      | porta do servidor HTTP. No Render é o próprio provedor que define   |
| `APP_ENV`        | `development`               | aparece no log; não muda comportamento                              |
| `DATABASE_URL`   | Postgres do docker-compose  | conexão com o banco. Em produção é **segredo**                      |
| `RUN_MIGRATIONS` | `true`                      | aplica as migrations pendentes ao subir; `false` desliga            |
| `CORS_ORIGINS`   | vazio                       | origens que o navegador pode usar, separadas por vírgula. Vazio desliga o CORS |

## Deploy

### O desenho, e por que ele é assim

O Cloudflare **não roda um binário Go**: um Worker é JavaScript rodando em V8,
não um processo Linux. Existe o Cloudflare Containers, que rodaria a nossa
imagem — mas só no plano Workers Paid (US$ 5/mês no mínimo).

Então o arranjo é: o endereço público fica no Cloudflare, de graça, e o
container Go roda no Render, também de graça.

```
navegador
    │  https://parmalt-api.<sua-conta>.workers.dev/api/v1/groups/...
    ▼
Worker (worker/index.ts, plano Free)   ← só repassa: nenhuma regra mora aqui
    │  fetch(UPSTREAM_URL + rota)
    ▼
Container Go no Render (plano free)    ← a API de verdade, do Dockerfile
    │  DATABASE_URL
    ▼
Postgres no Neon (plano free)
```

Três coisas que vale saber antes de começar:

1. **O Cloudflare não tem Postgres gerenciado.** Ele tem D1 (SQLite), KV e R2 —
   nada que sirva para o nosso schema, que usa `gen_random_uuid()`, FK composta,
   `SELECT ... FOR UPDATE` e uma view. Então o banco fica em outro provedor e a
   API o alcança pela internet, com `sslmode=require`.
2. **O container dorme.** O Render free desliga o serviço depois de 15 minutos
   sem acesso, e acordar leva algumas dezenas de segundos. Por isso o Worker
   tenta de novo por até 45s antes de desistir, e por isso existe o cron de 10
   em 10 minutos no `wrangler.jsonc` batendo em `/health`.
3. **Por que o Worker na frente, se o Render já dá uma URL?** Porque o domínio
   público passa a ser seu, no Cloudflare: dá para trocar o provedor da API
   depois mexendo só em `UPSTREAM_URL`, e o frontend (Cloudflare Pages, também
   free) fica na mesma conta.

### O que cada arquivo faz

| arquivo             | papel                                                                            |
| ------------------- | -------------------------------------------------------------------------------- |
| `Dockerfile`        | em duas etapas: a primeira compila com o Go, a segunda guarda só o binário numa imagem sem shell (`distroless`). Menos coisa na imagem, menos coisa para invadir |
| `.dockerignore`     | o que não entra no build: `.git`, `.env`, testes, binários locais                 |
| `render.yaml` (raiz)| descreve o serviço no Render: constrói o `backend/Dockerfile`, plano free, health check em `/health` |
| `wrangler.jsonc`    | configuração do Worker: nome, `UPSTREAM_URL` e o cron que mantém o container acordado |
| `worker/index.ts`   | o repasse: mantém rota, método, corpo e headers, e tenta de novo enquanto o container está subindo |
| `package.json`      | só para ter o `wrangler` instalado; a API não depende de Node                     |
| `db/migrate.go`     | aplica as migrations pendentes ao subir, com trava no banco para que dois containers subindo juntos não briguem |

### Passo a passo do primeiro deploy

**1. Um Postgres em algum lugar.** Crie um banco gratuito no
[Neon](https://neon.com) e copie a connection string. Ela tem de exigir TLS —
o tráfego vai pela internet:

```
postgresql://usuario:senha@ep-algo.us-east-2.aws.neon.tech/neondb?sslmode=require&channel_binding=require
```

Cole do jeito que o Neon der, inclusive o `channel_binding=require`: o pgx
entende esse parâmetro e exige o channel binding no SCRAM.

Pegue a string **direta**, não a que tem `-pooler` no host. A versão com
pooler serve a aplicação que abre muitas conexões de lugares diferentes; a
nossa é um container só, com o próprio pool — e a documentação do Neon
recomenda conexão direta para rodar migrations, que é o que a API faz ao subir.

A região do Neon e a do Render têm de ser a mesma, ou perto disso: cada ida ao
banco paga a distância. O `render.yaml` usa `ohio`, que casa com a região
`AWS US East 2 (Ohio)` do Neon.

No plano free a instância do Neon hiberna depois de 5 minutos sem consulta, e
a primeira consulta depois disso espera ~1s para ela acordar. Por isso o pool
descarta conexão guardada por mais de 4 minutos (`ConnMaxIdleTime` em
`db/db.go`): conexão para uma instância hibernada está morta.

Não use o Postgres free do Render: ele expira em 30 dias.

**2. Prepare o schema** (opcional, mas bom para ver o erro de conexão agora e
não no deploy):

```powershell
$env:DATABASE_URL = "postgres://...sslmode=require"
.\make.ps1 run-migration
```

**3. Suba a API no Render.** Em *Blueprints > New Blueprint* aponte para o
repositório: ele lê o `render.yaml` da raiz e cria o serviço. Na importação o
Render pede `DATABASE_URL` e `CORS_ORIGINS` (as marcadas com `sync: false`) —
`DATABASE_URL` é a string do passo 1, e `CORS_ORIGINS` pode ficar em branco
enquanto não existe frontend.

Dá no mesmo criar o serviço na mão (*New > Web Service*, runtime Docker, root
directory `backend`, plano Free); o `render.yaml` existe para a configuração
ficar versionada.

No fim, copie a URL do serviço (algo como `https://parmalt-api.onrender.com`) e
confira:

```bash
curl https://parmalt-api.onrender.com/health
```

**4. Suba o Worker.** Primeiro, coloque a URL do passo 3 em `UPSTREAM_URL`, no
`wrangler.jsonc`. Depois (precisa de Node 20 ou mais novo):

```bash
cd backend
npm install
npx wrangler login     # abre o navegador para entrar na conta Cloudflare
npx wrangler deploy    # ou: make deploy
```

Ele imprime a URL do Worker no fim. É ela que o frontend vai usar:

```bash
curl https://parmalt-api.<sua-conta>.workers.dev/health
```

**5. Libere o frontend** quando ele existir: ponha a origem dele em
`CORS_ORIGINS`, no painel do Render (*Environment*). O CORS é da API, não do
Worker.

### Rodar na máquina antes de publicar

O Worker, apontando para o `UPSTREAM_URL` configurado:

```bash
cd backend
npx wrangler dev     # ou: make worker-dev
```

A imagem da API, contra o Postgres do docker-compose:

```bash
make docker-build
docker run --rm -p 8081:8080 \
  -e DATABASE_URL="postgres://postgres:postgres@host.docker.internal:5432/amigo_secreto?sslmode=disable" \
  parmalt-api:local
```

### A pipeline (GitHub Actions)

`.github/workflows/backend.yml`, na raiz do repositório. Dois jobs:

| job      | quando roda                     | o que faz                                                          |
| -------- | ------------------------------- | ------------------------------------------------------------------ |
| `testes` | todo push e todo pull request   | `gofmt -l` (falha se algum arquivo está fora do padrão), `go vet`, `go test -tags=integration` — os testes de integração sobem Postgres com testcontainers, e o runner do GitHub já tem Docker — e `npm run typecheck` no Worker |
| `deploy` | só push em `main`, e só se `testes` passou | chama o deploy hook do Render (sobe a API), publica o Worker com `wrangler deploy` e no fim bate em `/health` até a API responder |

`needs: test` é o que garante a ordem: commit que quebra teste não é publicado.
É também por isso que o `render.yaml` desliga o auto-deploy — se o Render
subisse a cada push, o teste não seria um portão, seria um aviso.

Para o job de deploy funcionar, configure no repositório
(*Settings > Secrets and variables > Actions*):

| nome                      | tipo       | onde se consegue                                              |
| ------------------------- | ---------- | ------------------------------------------------------------- |
| `RENDER_DEPLOY_HOOK_URL`  | *secret*   | no serviço do Render: *Settings > Deploy Hook*                |
| `CLOUDFLARE_API_TOKEN`    | *secret*   | Cloudflare: *My Profile > API Tokens*, modelo **Edit Cloudflare Workers** |
| `CLOUDFLARE_ACCOUNT_ID`   | *secret*   | id da conta, no painel do Cloudflare                          |
| `API_BASE_URL`            | *variable* | a URL do Worker; sem ela o health check é pulado, não falha   |

Cada passo do deploy é pulado se o segredo dele não existir — assim a pipeline
já serve como portão de teste antes de você ter conta em tudo.

### Migrations no deploy

O schema sobe junto com o binário: `db/migrations/*.sql` entra na imagem por
`go:embed`, e ao subir a API aplica o que ainda falta. Duas proteções, porque
o container pode subir mais de uma vez ao mesmo tempo:

- `pg_advisory_xact_lock` — uma trava no banco. O segundo container espera o
  primeiro terminar em vez de aplicar o mesmo arquivo em paralelo.
- tabela `schema_migrations` — guarda o nome de cada arquivo já aplicado, então
  nada roda duas vezes.

Por isso **toda migration tem de ser segura para rodar de novo** (`IF NOT
EXISTS`, `OR REPLACE`): é o que permite registrar um arquivo que alguém já
tinha aplicado na mão. Para aplicar o schema em outro passo do deploy, suba a
API com `RUN_MIGRATIONS=false`.

### Limites conhecidos

- Dois cold starts em série, quando ninguém usa a API há um tempo: o do Worker
  é de milissegundos, o do container no Render chega a dezenas de segundos. O
  cron de 10 em 10 minutos evita isso, ao custo de manter o serviço ligado
  ~744h das 750h/mês do plano free do Render. Se preferir não gastar a cota,
  apague o bloco `triggers` do `wrangler.jsonc` — e aí a primeira requisição
  depois da pausa espera.
- O plano free do Render dá 512 MB de RAM e CPU compartilhada. Sobra para uma
  API que só conversa com o Postgres.
- `worker/index.ts` passa pelo compilador do TypeScript na pipeline, mas o
  comportamento dele só se confere de verdade com `wrangler dev` /
  `wrangler deploy` na conta: não há teste automático para o repasse.
- Se um dia quiser tudo no Cloudflare, é o plano Workers Paid: o `Dockerfile`
  continua servindo, e o Worker passa a ligar um Container em vez de repassar.

## Próximos passos

As quatro rotas do fluxo estão prontas, cobertas por teste, empacotadas em
imagem e com pipeline. O que falta não é mais backend de amigo secreto:

1. O frontend em React, consumindo essas rotas — o `result_token` é o que ele
   guarda no navegador depois do sorteio. Ao publicá-lo, a origem dele entra em
   `CORS_ORIGINS`.
2. Um domínio próprio no lugar do `*.workers.dev`, se for o caso.
