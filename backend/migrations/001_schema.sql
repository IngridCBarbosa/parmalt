-- Amigo secreto: modelagem inicial (PostgreSQL 13+)
--
-- Fluxo:
--   1. Criar: insere o grupo e todos os participantes numa transação
--      (mínimo de 3 participantes, validado na aplicação).
--   2. Participar: quem tem o link vê a lista de nomes, escolhe o seu e
--      clica em "sortear". O sorteio acontece nesse clique, numa transação
--      com SELECT ... FOR UPDATE no grupo.

CREATE TABLE grupos (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nome       TEXT        NOT NULL CHECK (length(trim(nome)) > 0),
    -- Vai na URL de participar. Gerado na aplicação com crypto/rand
    -- (ex.: 16 bytes em base64url), nunca o id.
    token_link TEXT        NOT NULL UNIQUE,
    criado_em  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE participantes (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    grupo_id    UUID        NOT NULL REFERENCES grupos (id) ON DELETE CASCADE,
    nome        TEXT        NOT NULL CHECK (length(trim(nome)) > 0),

    -- Preenchidos juntos, no momento em que a pessoa sorteia.
    amigo_id    UUID UNIQUE, -- ninguém é tirado duas vezes
    sorteado_em TIMESTAMPTZ,
    -- Hash (sha256) de um token aleatório devolvido ao navegador no sorteio.
    -- Só quem tem o token consegue ver o resultado de novo.
    token_hash  BYTEA,

    criado_em   TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- Alvo da FK composta abaixo.
    CONSTRAINT participantes_grupo_id_id_key UNIQUE (grupo_id, id),

    -- O amigo precisa ser do mesmo grupo.
    CONSTRAINT amigo_do_mesmo_grupo
        FOREIGN KEY (grupo_id, amigo_id) REFERENCES participantes (grupo_id, id),

    -- Ninguém tira a si mesmo.
    CONSTRAINT nao_tira_a_si_mesmo CHECK (amigo_id <> id),

    -- Ou ainda não sorteou (tudo nulo) ou já sorteou (tudo preenchido).
    CONSTRAINT sorteio_completo CHECK (num_nulls(amigo_id, sorteado_em, token_hash) IN (0, 3))
);

-- Evita "Ana" e "ana" no mesmo grupo, que confundiriam na hora de escolher o nome.
-- A aplicação faz o trim antes de inserir.
CREATE UNIQUE INDEX participantes_nome_unico ON participantes (grupo_id, lower(nome));

-- O que a tela de participar pode ver: nunca expõe amigo_id nem token_hash.
-- Quem já sorteou aparece desabilitado na lista.
CREATE VIEW participantes_publico AS
SELECT id,
       grupo_id,
       nome,
       amigo_id IS NOT NULL AS ja_sorteou
FROM participantes;
