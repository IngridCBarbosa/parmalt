// Os resultados de sorteio guardados neste navegador.
//
// O result_token sai da API uma única vez, na resposta do sorteio: no banco
// fica só o sha256 dele. Quem perde o token perde o acesso ao resultado, e
// nem quem tem o banco consegue recuperá-lo. Então este arquivo guarda a
// única cópia que existe — é o "o resultado fica guardado só neste celular"
// da tela, dito em código.
//
// localStorage e não sessionStorage: fechar a aba não pode apagar o
// resultado. Uma chave por sorteio, para quem participa de dois grupos ter
// os dois guardados — e, dentro dela, uma entrada por pessoa: um celular
// passado de mão em mão na sala é o caso comum, e o segundo sorteio não pode
// apagar o token do primeiro.

/** O que ficou guardado de um sorteio. */
export interface StoredResult {
  /** Quem sorteou, como a pessoa se escolheu na lista. */
  participantId: string;
  participantName: string;
  /** Quem ela tirou. */
  friendName: string;
  /** A senha do resultado. Só com ela a API mostra o par de novo. */
  resultToken: string;
  /** Quando foi, em ISO. Serve para saber qual é o mais recente. */
  drawnAt: string;
}

/** Uma chave por link_token de grupo. */
function keyFor(linkToken: string): string {
  return `parmalt:result:${linkToken}`;
}

/**
 * Guarda o resultado desta pessoa, ao lado dos outros que este navegador já
 * tenha deste sorteio. Devolve false quando o navegador não deixou gravar —
 * aba privada, armazenamento cheio ou desligado. Quem chama precisa saber:
 * sem isso gravado, o resultado só existe na tela que está aberta.
 */
export function saveResult(linkToken: string, result: StoredResult): boolean {
  // Sortear de novo com o mesmo nome a API não deixa (409), mas se um dia
  // deixar, o token novo é o que vale.
  const kept = readResults(linkToken).filter(
    (saved) => saved.participantId !== result.participantId,
  );

  try {
    window.localStorage.setItem(keyFor(linkToken), JSON.stringify([...kept, result]));
    return true;
  } catch {
    return false;
  }
}

/** Tudo o que este navegador guarda deste sorteio, do mais antigo ao mais novo. */
export function readResults(linkToken: string): StoredResult[] {
  let raw: string | null;
  try {
    raw = window.localStorage.getItem(keyFor(linkToken));
  } catch {
    return [];
  }

  if (raw === null) {
    return [];
  }

  let parsed: unknown;
  try {
    parsed = JSON.parse(raw);
  } catch {
    // Conteúdo estragado não é motivo para quebrar a tela: é como não ter.
    return [];
  }

  if (Array.isArray(parsed)) {
    return parsed.filter(isStoredResult);
  }

  // Formato antigo: um resultado só, gravado direto. Continua valendo — era
  // assim que a primeira versão do app guardava, e o token é o mesmo.
  return isStoredResult(parsed) ? [parsed] : [];
}

/**
 * Um resultado guardado. Com participantId, o daquela pessoa; sem ele, o
 * último sorteio feito neste navegador — que é o de quem acabou de sair da
 * tela do sorteio.
 */
export function readResult(linkToken: string, participantId?: string): StoredResult | null {
  const results = readResults(linkToken);

  if (participantId !== undefined) {
    return results.find((saved) => saved.participantId === participantId) ?? null;
  }

  return results.reduce<StoredResult | null>(
    (latest, saved) => (latest === null || saved.drawnAt > latest.drawnAt ? saved : latest),
    null,
  );
}

/** Esquece o resultado de uma pessoa. Usado quando a API não o reconhece. */
export function forgetResult(linkToken: string, participantId: string): void {
  const kept = readResults(linkToken).filter((saved) => saved.participantId !== participantId);

  try {
    if (kept.length === 0) {
      window.localStorage.removeItem(keyFor(linkToken));
      return;
    }
    window.localStorage.setItem(keyFor(linkToken), JSON.stringify(kept));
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
