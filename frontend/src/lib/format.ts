// Como o combinado do presente aparece na tela.
//
// A API entrega os dois campos crus (centavos e "AAAA-MM-DD"); dar formato é
// trabalho da tela, e mora aqui para as três que mostram o combinado
// (participar, resultado e link pronto) dizerem a mesma coisa.

/**
 * O valor sugerido, como no protótipo: "R$ 50".
 *
 * Vem em centavos da API. Os centavos só aparecem quando existem: 5000 é
 * "R$ 50" e 4990 é "R$ 49,90" — ninguém combina presente em "R$ 50,00".
 *
 * Sem valor é "Livre", o chip da tela de criar e o nulo do banco.
 */
export function formatValue(cents: number | null): string {
  if (cents === null) {
    return "Livre";
  }

  const whole = cents % 100 === 0;
  const value = (cents / 100).toLocaleString("pt-BR", {
    minimumFractionDigits: whole ? 0 : 2,
    maximumFractionDigits: 2,
  });

  return `R$ ${value}`;
}

/** Os meses como o protótipo os escreve: três letras, minúsculas. */
const months = ["jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez"];

/**
 * O dia da troca, curto: "24 dez".
 *
 * A data chega como "AAAA-MM-DD" e é lida aos pedaços, sem passar por Date:
 * new Date("2026-12-24") é meia-noite em UTC, e num fuso a oeste do nosso
 * isso mostraria o dia 23.
 *
 * Sem data é "A combinar" — o grupo existe, o dia é que ainda não.
 */
export function formatDay(date: string | null): string {
  if (date === null) {
    return "A combinar";
  }

  const parts = date.split("-");
  if (parts.length !== 3) {
    return "A combinar";
  }

  const month = months[Number(parts[1]) - 1];
  if (month === undefined) {
    return "A combinar";
  }

  return `${Number(parts[2])} ${month}`;
}
