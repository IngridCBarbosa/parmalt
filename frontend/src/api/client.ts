// Base das chamadas à API: endereço, erro tipado e leitura do JSON.
//
// Nenhuma regra de negócio mora aqui, e nenhuma tela chama fetch direto.

const configuredApiUrl = import.meta.env.VITE_API_URL;

/**
 * Endereço da API. Em produção é o Worker na Cloudflare; para apontar para a
 * API local, crie um .env com VITE_API_URL=http://localhost:8080.
 *
 * Vazio conta como não configurado, e não como "endereço vazio": na pipeline
 * a variável existe sempre, e quando ninguém a preencheu ela chega como "".
 * Com `??` isso passaria batido e todas as chamadas virariam caminho
 * relativo — o app pediria /api/v1/... para si mesmo.
 */
export const apiUrl: string =
  configuredApiUrl === undefined || configuredApiUrl === ""
    ? "https://parmalt-api.iclb.workers.dev"
    : configuredApiUrl;

/** Header que leva o token do sorteio. Não vai na URL de propósito. */
export const resultTokenHeader = "X-Result-Token";

/**
 * Erro vindo da API, já com o status e a mensagem que ela devolveu no
 * campo "error". As telas decidem o que mostrar a partir do status.
 */
export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

/** Erro de rede: a API não respondeu (fora do ar, sem internet, CORS). */
export class NetworkError extends Error {
  constructor(cause: unknown) {
    super("could not reach the api");
    this.name = "NetworkError";
    this.cause = cause;
  }
}

/** request chama a API e devolve o JSON já tipado, ou lança um dos erros acima. */
export async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  let response: Response;

  try {
    response = await fetch(`${apiUrl}${path}`, {
      ...init,
      headers: {
        Accept: "application/json",
        ...init.headers,
      },
    });
  } catch (cause) {
    // fetch só rejeita quando nem chegou a ter resposta. Status de erro
    // (400, 404, 500) chegam normalmente e são tratados abaixo.
    throw new NetworkError(cause);
  }

  const body: unknown = await readJSON(response);

  if (!response.ok) {
    throw new ApiError(response.status, errorMessage(body, response.status));
  }

  return body as T;
}

/** Atalho para requisição com corpo em JSON. */
export function requestJSON<T>(path: string, method: string, body: unknown): Promise<T> {
  return request<T>(path, {
    method,
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}

/** Confere se a API está de pé. Não toca no banco. */
export function health(): Promise<{ status: string; time: string }> {
  return request("/health");
}

async function readJSON(response: Response): Promise<unknown> {
  const text = await response.text();
  if (text === "") {
    return null;
  }
  try {
    return JSON.parse(text);
  } catch {
    return null;
  }
}

/** A API recusa sempre no formato {"error": "..."}. */
function errorMessage(body: unknown, status: number): string {
  if (body !== null && typeof body === "object" && "error" in body) {
    const message = (body as { error: unknown }).error;
    if (typeof message === "string" && message !== "") {
      return message;
    }
  }
  return `request failed with status ${status}`;
}
