# parmalt — frontend

Interface do amigo secreto. React 19 com TypeScript, empacotado pelo Vite.
Consome a API que está em `../backend`.

## Rodar

```powershell
npm install
npm run dev
```

Abre em http://localhost:5173 e aponta, por padrão, para a API em produção
(o Worker na Cloudflare). Para apontar para a API local, crie um `.env`:

```
VITE_API_URL=http://localhost:8080
```

| comando           | o que faz                                      |
| ----------------- | ---------------------------------------------- |
| `npm run dev`     | servidor de desenvolvimento, com recarga        |
| `npm run build`   | checa os tipos e gera `dist/`                   |
| `npm run preview` | serve o `dist/` como em produção                |
| `npm run lint`    | oxlint                                          |

## Estrutura

```
frontend/
├── index.html
├── .env.example           # VITE_API_URL e VITE_LINK_HOST
└── src/
    ├── main.tsx           # ponto de entrada
    ├── App.tsx            # as rotas
    ├── index.css          # tokens, animações e o esqueleto de tela
    ├── api/
    │   ├── client.ts      # endereço, fetch base, ApiError e NetworkError
    │   └── group.ts       # as quatro rotas + conversão do JSON
    ├── components/        # pedaços de tela reusados
    ├── lib/               # o que não desenha: formato, estado, armazenamento
    ├── screens/           # uma tela por arquivo, uma rota cada
    └── types/
        └── group.ts       # os modelos que as telas usam
```

Um arquivo por entidade, como no backend: o que é do grupo está em
`group.ts` na camada que for. Nome de arquivo em inglês, comentário em
português.

## As rotas

| rota                  | tela              | o que acontece                               |
| --------------------- | ----------------- | -------------------------------------------- |
| `/`                   | `Home`            | participar ou criar                          |
| `/entrar`             | `JoinGroup`       | cola o link; confere na API antes de seguir  |
| `/s/:token`           | `PickParticipant` | escolhe o próprio nome e confirma            |
| `/s/:token/sortear`   | `DrawFriend`      | o `POST /draw`, com a caixa chacoalhando     |
| `/s/:token/resultado` | `ShowResult`      | quem saiu, e o print para salvar             |
| `/novo`               | `NewGroupInfo`    | nome, valor e data do grupo                  |
| `/novo/pessoas`       | `NewGroupPeople`  | a lista de nomes; o `POST /groups` sai daqui |
| `/novo/link/:token`   | `GroupLink`       | o link pronto, para mandar ao grupo          |

O link que se compartilha é `/s/:token`, com o `link_token` da API — id de
grupo e de participante nunca vão na URL.

Criar são duas telas e uma chamada só: `/novo` e `/novo/pessoas` dividem um
rascunho em memória (a rota `NewGroup` as envolve), e o grupo só nasce no
"Gerar link". O endereço do link pronto carrega o token porque a API não tem
como devolver o link de um grupo depois — perdido ali, o grupo fica órfão.

## O que fica guardado no navegador

| chave                     | o que é                                                  |
| ------------------------- | -------------------------------------------------------- |
| `parmalt:result:{token}`  | uma lista: um resultado e um `result_token` por pessoa   |
| `parmalt:created:{token}` | o resumo do grupo recém-criado, para a tela do link      |

Os resultados ficam numa lista, e não num só, porque o celular passado de
mão em mão na sala é o caso comum: o sorteio da segunda pessoa não pode
apagar o token da primeira. A tela de escolher o nome mostra `VER` em quem
sorteou ali e leva de volta ao resultado.

O `result_token` sai da API uma única vez: no banco fica só o sha256 dele.
Perder essa chave é perder o acesso ao resultado, e nem quem tem o banco
consegue recuperá-la — por isso a tela de resultado oferece salvar a imagem.

## A camada de API

As telas nunca chamam `fetch`. Elas chamam `api/group.ts`, que devolve os
modelos de `types/group.ts` — em camelCase, com `createdAt` já como `Date`.
O formato que a API usa (`link_token`, `has_drawn`, `result_token`) fica
dentro de `api/group.ts` e não vaza para o resto.

Erros vêm tipados:

| erro           | quando acontece                                       |
| -------------- | ------------------------------------------------------ |
| `ApiError`     | a API respondeu recusando: tem `status` e a mensagem dela |
| `NetworkError` | a API não respondeu: fora do ar, sem internet, ou CORS |

A mensagem da API é em inglês e nunca vai para a tela: cada tela traduz pelo
`status` (404 é "sorteio não encontrado", 409 é "esse nome já sorteou") e o
resto vira um recado genérico em português.

## Ainda falta

- Testes automatizados. Não há runner instalado; `extractLinkToken`,
  `lib/format.ts` e as regras de nome de `lib/newGroup.ts` são os candidatos
  óbvios.

## CORS

Enquanto `CORS_ORIGINS` estiver vazio no serviço do Render, o navegador
bloqueia qualquer chamada vinda do `localhost`. Para desenvolver contra a API
em produção, a origem `http://localhost:5173` precisa entrar nessa variável.
Rodando contra a API local, o mesmo vale para o `.env` do backend.
