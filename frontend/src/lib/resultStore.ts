// O resultado do sorteio guardado neste navegador.
//
// O result_token sai da API uma única vez, na resposta do sorteio: no banco
// fica só o sha256 dele. Quem perde o token perde o acesso ao resultado, e
// nem quem tem o banco consegue recuperá-lo. Então este arquivo guarda a
// única cópia que existe — é o "o resultado fica guardado só neste celular"
// da tela, dito em código.
//
// localStorage e não sessionStorage: fechar a aba não pode apagar o
// resultado. E uma chave por sorteio, para quem participa de dois grupos ter
// os dois guardados.

/** O que ficou guardado de um sorteio. */
export interface StoredResult {
  /** Quem sorteou, como a pessoa se escolheu na lista. */
  participantId: string;
  participantName: string;
  /** Quem ela tirou. */
  friendName: string;
  /** A senha do resultado. Só com ela a API mostra o par de novo. */
  resultToken: string;
  /** Quando foi, em ISO. Serve para dizer desde quando está guardado. */
  drawnAt: string;
}

/** Uma chave por link_token de grupo. */
function keyFor(linkToken: string): string {
  return `parmalt:result:${linkToken}`;
}

/**
 * Guarda o resultado. Devolve false quando o navegador não deixou gravar —
 * aba privada, armazenamento cheio ou desligado. Quem chama precisa saber:
 * sem isso gravado, o resultado só existe na tela que está aberta.
 */
export function saveResult(linkToken: string, result: StoredResult): boolean {
  try {
    window.localStorage.setItem(keyFor(linkToken), JSON.stringify(result));
    return true;
  } catch {
    return false;
  }
}

/** Lê o resultado guardado deste sorteio, ou null se não há nenhum aqui. */
export function readResult(linkToken: string): StoredResult | null {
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
    return isStoredResult(parsed) ? parsed : null;
  } catch {
    // Conteúdo estragado não é motivo para quebrar a tela: é como não ter.
    return null;
  }
}

/** Esquece o resultado deste sorteio. Usado quando a API não o reconhece. */
export function forgetResult(linkToken: string): void {
  try {
    window.localStorage.removeItem(keyFor(linkToken));
  } catch {
    // Não poder apagar não muda nada do que a tela vai fazer em seguida.
  }
}

/**
 * Confere o que veio do localStorage campo por campo. É dado de fora: pode
 * ter sido escrito por uma versão antiga do app, ou à mão.
 */
function isStoredResult(value: unknown): value is StoredResult {
  if (value === null || typeof value !== "object") {
    return false;
  }

  const fields: (keyof StoredResult)[] = [
    "participantId",
    "participantName",
    "friendName",
    "resultToken",
    "drawnAt",
  ];

  return fields.every((field) => typeof (value as Record<string, unknown>)[field] === "string");
}
