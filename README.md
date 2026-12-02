# parmalt

Aplicação web de **sorteio de amigo secreto**: uma pessoa cria o grupo com os
nomes dos participantes e compartilha um link; quem recebe o link escolhe o
próprio nome, clica em sortear e vê na hora quem tirou.

## Como funciona

**Criar.** A organizadora dá um nome ao amigo secreto e adiciona os
participantes (mínimo de 3). O sistema devolve um link com um código aleatório
— o link é a única porta de entrada, não existe login.

**Participar.** Quem abre o link vê a lista de nomes do grupo, escolhe o seu e
clica em sortear. O sorteio acontece nesse clique: o sistema escolhe um nome
entre os que ainda não foram tirados, exceto o da própria pessoa, e mostra o
resultado na tela.

Duas regras sustentam esse fluxo:

- **Ninguém fica sem par.** Quando só faltam duas pessoas sortearem e o nome da
  outra ainda está disponível, quem clica tira ela, sem sorteio. Sem essa regra,
  a última pessoa pode chegar e encontrar só o próprio nome sobrando.
- **Dois cliques ao mesmo tempo não tiram a mesma pessoa.** Cada sorteio roda
  numa transação que trava o grupo no banco.

E o sorteio é segredo: a listagem de nomes nunca devolve quem tirou quem, nem
para quem criou o grupo. Depois de sortear, o nome da pessoa aparece
desabilitado na lista, e só o navegador dela — que guardou um token secreto —
consegue ver o resultado de novo.

## Estrutura

Monorepo, com os dois lados no mesmo repositório para que uma mudança de API e
de tela caiba no mesmo commit:

```
parmalt/
├── backend/     # API em Go + migrations do Postgres
└── frontend/    # React (ainda não iniciado)
```

## Stack

- **Backend:** Go, com chi (rotas) e gorm (banco). Roda em Windows e Linux.
- **Banco:** PostgreSQL 13+.
- **Frontend:** React.

## Estado atual

O backend tem a estrutura montada e sobe, mas só o endpoint `/health` responde
de verdade — as rotas do amigo secreto devolvem 501 até serem implementadas. O
schema do banco está em `backend/db/migrations/001_create_tables_groups_and_participants.sql`. O frontend ainda
não foi iniciado.

## Como rodar

```bash
cd backend
go run .
```

A API sobe em http://localhost:8080. Detalhes, atalhos de build e a lista de
endpoints estão em [backend/README.md](backend/README.md).
