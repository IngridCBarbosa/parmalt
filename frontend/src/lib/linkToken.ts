// O código do sorteio dentro do link que a pessoa cola.
//
// O link que se compartilha é <domínio>/s/<token>, e o token é o link_token da
// API: 16 bytes em base64url, 22 caracteres do alfabeto A-Z a-z 0-9 _ -.
//
// O protótipo validava com /amigo\.secreto\/s\/([A-Za-z0-9-]{4,})/, que recusa
// o `_` — e token de verdade tem `_` (ex.: gY3oCOKgH47tDm_A_xDqmQ). Aqui o
// alfabeto é o certo, e o domínio não entra na conta: o app pode mudar de
// endereço, e links antigos continuam valendo.

/** Um código de sorteio: o alfabeto do base64url, nada além dele. */
const tokenOnly = /^[A-Za-z0-9_-]{4,}$/;

/** O mesmo código, mas depois de /s/ dentro de um link. */
const tokenInLink = /\/s\/([A-Za-z0-9_-]{4,})/;

/**
 * Tira o código do que foi colado. Aceita o link inteiro (com ou sem
 * https://, com ou sem ?query no fim) e também só o código, que é o que sai
 * quando alguém copia a metade da mensagem.
 *
 * Devolve null quando não há nada que pareça um código — a tela diz à pessoa
 * o que fazer. Existir não é o mesmo que ser válido: se o sorteio existe, só
 * a API sabe.
 */
export function extractLinkToken(pasted: string): string | null {
  const text = pasted.trim();
  if (text === "") {
    return null;
  }

  const inLink = tokenInLink.exec(text);
  if (inLink !== null) {
    return inLink[1];
  }

  if (tokenOnly.test(text)) {
    return text;
  }

  return null;
}

const configuredHost = import.meta.env.VITE_LINK_HOST;

/**
 * O domínio que aparece nos links do sorteio: {domínio}/s/{código}.
 *
 * É um só lugar de propósito. Trocar de domínio é mexer em VITE_LINK_HOST e
 * construir de novo — todo link mostrado e compartilhado muda junto. Colar
 * não depende disto: extractLinkToken aceita qualquer domínio, então links
 * antigos continuam entrando.
 *
 * O padrão, "amigo.secreto", é o domínio de exemplo do protótipo e não
 * existe de verdade: em produção a variável tem de estar preenchida, ou os
 * links que as pessoas mandarem umas às outras não levam a lugar nenhum.
 * Vazio conta como não configurado — na pipeline a variável sempre existe.
 */
export const linkHost: string =
  configuredHost === undefined || configuredHost === "" ? "amigo.secreto" : configuredHost;

/** Como o link começa, sem o protocolo. É o que vai no placeholder do campo. */
export function linkPrefix(): string {
  return `${linkHost}/s/`;
}

/** O link completo de um sorteio, o que vai na conversa do grupo. */
export function shareLink(token: string): string {
  return `https://${linkHost}/s/${token}`;
}
