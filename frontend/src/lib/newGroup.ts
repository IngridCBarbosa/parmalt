// O rascunho do sorteio que está sendo criado, e as regras dos nomes.
//
// Criar um grupo são duas telas (dados e pessoas) mas uma única chamada à
// API: o POST só acontece no "Gerar link". Até lá tudo vive aqui, em memória,
// compartilhado pelas duas telas através da rota que as envolve — por isso o
// useOutletContext. Trocar de passo não perde o que já foi digitado.
//
// Recarregar a página perde, e isso é aceito: um rascunho meio preenchido em
// localStorage reapareceria semanas depois, no meio de outro sorteio.

import { useOutletContext } from "react-router-dom";

/** Pessoa da lista enquanto o grupo não existe: id só para o React. */
export interface DraftPerson {
  id: string;
  name: string;
}

export interface NewGroupDraft {
  /** Nome do grupo, como foi digitado. */
  name: string;
  /** O rótulo do chip escolhido. Vazio é nenhum chip marcado. */
  valueChip: string;
  /** "AAAA-MM-DD" do campo de data. Vazio é sem dia marcado. */
  exchangeDate: string;
  people: DraftPerson[];
  /** Qual das pessoas é quem está criando. Null é ninguém marcado ainda. */
  meId: string | null;
}

export interface NewGroupContext {
  draft: NewGroupDraft;
  /** Muda só os campos informados, como o setState de classe. */
  patch: (changes: Partial<NewGroupDraft>) => void;
}

/**
 * Os valores sugeridos da tela. "Livre" é um chip como os outros, e vale o
 * mesmo que não escolher nenhum: nulo na API, "Livre" na tela de quem entra.
 */
export const valueChips: { label: string; cents: number | null }[] = [
  { label: "R$ 30", cents: 3_000 },
  { label: "R$ 50", cents: 5_000 },
  { label: "R$ 100", cents: 10_000 },
  { label: "Livre", cents: null },
];

/** O rascunho de um sorteio ainda vazio. O protótipo já chega com R$ 50. */
export const emptyDraft: NewGroupDraft = {
  name: "",
  valueChip: "R$ 50",
  exchangeDate: "",
  people: [],
  meId: null,
};

/** Mínimo para o sorteio não entregar os pares. O mesmo do backend. */
export const minPeople = 3;

/** Teto do grupo. O mesmo do backend, e o limite do que cabe na lista. */
export const maxPeople = 30;

/** Até onde vai um nome de pessoa. Não é regra da API: é o que cabe na linha. */
export const maxNameLength = 24;

/** Até onde vai o nome do grupo. Também é o que cabe no título da tela. */
export const maxGroupNameLength = 40;

/** O rascunho das telas de criar, vindo da rota que as envolve. */
export function useNewGroupDraft(): NewGroupContext {
  return useOutletContext<NewGroupContext>();
}

/** Quantos centavos o chip escolhido vale, para mandar à API. */
export function draftValueCents(draft: NewGroupDraft): number | null {
  return valueChips.find((chip) => chip.label === draft.valueChip)?.cents ?? null;
}

/**
 * Arruma o nome digitado: tira espaço das pontas, junta espaço repetido do
 * meio e sobe a primeira letra. O resto fica como veio — "Ana Clara" e
 * "ana clara" viram "Ana clara", mas "MARIA" continua "MARIA", que é como
 * alguém escreve o próprio apelido de propósito.
 */
export function normalizePersonName(typed: string): string {
  const name = typed.trim().replace(/\s+/g, " ");
  if (name === "") {
    return "";
  }
  return name.charAt(0).toUpperCase() + name.slice(1);
}

/**
 * Se dois nomes são o mesmo nome para quem vai escolher na lista. Ignora
 * maiúsculas e acentos: "Ana" e "ana" são a mesma pessoa na hora de tocar,
 * e deixar as duas na lista é como não ter nome nenhum.
 *
 * O backend também recusa repetido, mas só sem acento é que a conferência
 * fica igual à da tela de escolher.
 */
export function sameName(a: string, b: string): boolean {
  return foldName(a) === foldName(b);
}

function foldName(name: string): string {
  return name
    .normalize("NFD")
    .replace(/\p{Diacritic}/gu, "")
    .toLowerCase();
}

let lastId = 0;

/** Um id para a linha da lista. Vive só enquanto a tela está aberta. */
export function newPersonId(): string {
  lastId += 1;
  return `p${String(lastId)}`;
}

/**
 * Hoje em "AAAA-MM-DD", no fuso de quem está olhando. Serve de mínimo para o
 * campo de data: sorteio marcado para ontem é sempre engano de digitação.
 */
export function today(): string {
  const now = new Date();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${String(now.getFullYear())}-${month}-${day}`;
}
