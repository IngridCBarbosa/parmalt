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
    ├── App.tsx            # casca; as telas ainda não existem
    ├── index.css          # tokens e reset
    ├── api/
    │   ├── client.ts      # endereço, fetch base, ApiError e NetworkError
    │   └── group.ts       # as quatro rotas + conversão do JSON
    └── types/
        └── group.ts       # os modelos que as telas usam
```

Um arquivo por entidade, como no backend: o que é do grupo está em
`group.ts` na camada que for.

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

## Decisões ainda em aberto

- **Roteamento.** O `link_token` vai na URL (`/g/:token`), então vai precisar
  de rotas. Falta escolher a biblioteca e desenhar os caminhos.
- **Onde guardar o `result_token`.** Ele é a única forma de rever o resultado;
  perdeu, acabou. Provavelmente `localStorage`, por `link_token`.
- **Idioma das mensagens de erro.** A API responde em inglês
  (`group not found`). A interface é em português, então em algum lugar isso
  precisa virar texto para pessoa — provavelmente um mapa por `status` e
  mensagem, na camada de tela.

## CORS

Enquanto `CORS_ORIGINS` estiver vazio no serviço do Render, o navegador
bloqueia qualquer chamada vinda do `localhost`. Para desenvolver contra a API
em produção, a origem `http://localhost:5173` precisa entrar nessa variável.
Rodando contra a API local, o mesmo vale para o `.env` do backend.
