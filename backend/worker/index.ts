/**
 * Worker que publica a API no Cloudflare sem precisar de plano pago.
 *
 * Por que existe: Worker roda JavaScript em V8, não um binário Go. Rodar o
 * nosso binário dentro do Cloudflare exigiria Containers, que só existe no
 * plano Workers Paid. Então o container Go roda em outro provedor (Render) e
 * este Worker, no plano gratuito, é o endereço público da API: recebe a
 * requisição e repassa para lá.
 *
 * Caminho de uma requisição:
 *   navegador → Worker (aqui) → container Go no Render → Postgres
 *
 * O que o Worker NÃO faz: regra de negócio, CORS, autenticação. Tudo isso é
 * da API. Aqui é só repasse — quanto menos este arquivo souber, melhor.
 */

/** Variáveis que o Worker recebe do Cloudflare (ver wrangler.jsonc). */
interface Env {
  /** Endereço do container Go, ex.: https://parmalt-api.onrender.com */
  UPSTREAM_URL: string;
}

/**
 * No plano gratuito do Render o container dorme depois de 15 minutos sem
 * acesso, e acordar leva algumas dezenas de segundos. Enquanto isso ele
 * recusa a conexão ou devolve 502, então tentamos de novo por um tempo.
 *
 * O limite total existe para não estourar o tempo da requisição no Cloudflare
 * (que corta em ~100s): é melhor devolver 503 com uma mensagem clara.
 */
const RETRY_DELAY_MS = 2_000;
const RETRY_BUDGET_MS = 45_000;

/** Status que indicam "ainda subindo", não "deu erro de verdade". */
const WAKING_UP = new Set([502, 503, 504]);

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    if (!env.UPSTREAM_URL) {
      return json(500, { error: "UPSTREAM_URL is not configured" });
    }
    return proxy(request, env.UPSTREAM_URL);
  },

  /**
   * Cron do wrangler.jsonc: bate em /health de vez em quando para o container
   * não dormir. Sem isso, quem abrir o link depois de um tempo parado espera
   * o container subir.
   */
  async scheduled(_event: ScheduledEvent, env: Env, ctx: ExecutionContext): Promise<void> {
    if (!env.UPSTREAM_URL) {
      return;
    }
    ctx.waitUntil(
      fetch(new URL("/health", env.UPSTREAM_URL).toString()).catch((error) => {
        console.error("failed to keep the upstream awake", error);
      }),
    );
  },
};

/** Repassa a requisição para o upstream, mantendo rota, método e corpo. */
async function proxy(request: Request, upstream: string): Promise<Response> {
  const incoming = new URL(request.url);
  const target = new URL(upstream);
  target.pathname = incoming.pathname;
  target.search = incoming.search;

  // O corpo é lido aqui, e não repassado como stream, porque stream só pode
  // ser lido uma vez — e a gente pode precisar tentar de novo.
  const body = request.method === "GET" || request.method === "HEAD"
    ? undefined
    : await request.arrayBuffer();

  const headers = new Headers(request.headers);
  // Host é do upstream agora; o resto conta para a API quem é o cliente.
  headers.delete("host");
  // Sem isto o Cloudflare pede a resposta comprimida por conta própria, e
  // como devolvemos a resposta do upstream como ela veio, o cliente recebe
  // um corpo em brotli que não pediu — e não consegue ler. Pedindo
  // "identity" a API responde em texto puro, e quem comprime para o
  // navegador é o próprio Cloudflare, na saída.
  headers.set("accept-encoding", "identity");
  const clientIP = request.headers.get("cf-connecting-ip");
  if (clientIP) {
    headers.set("x-forwarded-for", clientIP);
  }
  headers.set("x-forwarded-proto", "https");
  headers.set("x-forwarded-host", incoming.host);

  const deadline = Date.now() + RETRY_BUDGET_MS;
  let lastError: unknown;

  for (let attempt = 1; ; attempt++) {
    try {
      const response = await fetch(target.toString(), {
        method: request.method,
        headers,
        body,
        redirect: "manual",
      });

      // 502/503/504 do upstream dormindo: espera e tenta de novo. Qualquer
      // outro status é resposta da API e volta como está, inclusive os erros
      // de regra (400, 404, 409).
      if (!WAKING_UP.has(response.status) || Date.now() >= deadline) {
        return response;
      }
      lastError = `upstream answered ${response.status}`;
    } catch (error) {
      lastError = error;
      if (Date.now() >= deadline) {
        break;
      }
    }

    console.log(`upstream not ready (attempt ${attempt})`, lastError);
    await sleep(RETRY_DELAY_MS);
  }

  console.error("the upstream did not answer in time", lastError);
  return json(503, { error: "the api is starting up, try again in a moment" });
}

function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "content-type": "application/json" },
  });
}

function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}
