// O sorteio recém-criado, guardado neste navegador.
//
// Quem cria o grupo é a única pessoa que tem o link no primeiro minuto de
// vida dele: a API não tem como devolver o link_token de um grupo depois, e
// não existe "meus sorteios" para procurar. Recarregar a tela do link sem
// isto aqui deixaria um grupo criado que ninguém mais consegue abrir.
//
// O endereço da tela já carrega o token (/novo/link/{token}), então o link em
// si sobrevive mesmo sem gravar nada. O que este arquivo salva é o resto: o
// resumo que a tela mostra e qual dos nomes é quem organizou.

/** O sorteio criado, do jeito que a tela do link precisa dele. */
export interface StoredGroup {
  linkToken: string;
  name: string;
  suggestedValueCents: number | null;
  exchangeDate: string | null;
  participants: { id: string; name: string }[];
  /** Qual participante é quem criou. Null quando não dá para saber. */
  meId: string | null;
}

function keyFor(linkToken: string): string {
  return `parmalt:created:${linkToken}`;
}

/**
 * Guarda o sorteio criado. Devolve false quando o navegador não deixou —
 * aba privada ou armazenamento cheio. Não é motivo para alarme: o link
 * continua no endereço da tela.
 */
export function saveCreated(group: StoredGroup): boolean {
  try {
    window.localStorage.setItem(keyFor(group.linkToken), JSON.stringify(group));
    return true;
  } catch {
    return false;
  }
}

/** Lê o sorteio criado deste token, ou null se este navegador não o criou. */
export function readCreated(linkToken: string): StoredGroup | null {
  let raw: string | null;
  try {
    raw = window.localStorage.getItem(keyFor(linkToken));
  } catch {
    return null;
  }

  if (raw === null) {
    return null;
  }

  try {
    const parsed: unknown = JSON.parse(raw);
    return isStoredGroup(parsed) ? parsed : null;
  } catch {
    return null;
  }
}

/** Confere o que veio do localStorage: é dado de fora, pode estar estragado. */
function isStoredGroup(value: unknown): value is StoredGroup {
  if (value === null || typeof value !== "object") {
    return false;
  }

  const group = value as Record<string, unknown>;

  if (typeof group.linkToken !== "string" || typeof group.name !== "string") {
    return false;
  }
  if (!isNumberOrNull(group.suggestedValueCents) || !isStringOrNull(group.exchangeDate)) {
    return false;
  }
  if (!isStringOrNull(group.meId)) {
    return false;
  }

  return Array.isArray(group.participants) && group.participants.every(isPerson);
}

function isPerson(value: unknown): value is { id: string; name: string } {
  if (value === null || typeof value !== "object") {
    return false;
  }
  const person = value as Record<string, unknown>;
  return typeof person.id === "string" && typeof person.name === "string";
}

function isNumberOrNull(value: unknown): value is number | null {
  return value === null || typeof value === "number";
}

function isStringOrNull(value: unknown): value is string | null {
  return value === null || typeof value === "string";
}
