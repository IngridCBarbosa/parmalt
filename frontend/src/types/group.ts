// Os modelos que as telas usam.
//
// O formato que a API devolve (snake_case) mora em api/ e não passa daqui:
// a tela não deveria precisar saber como o backend nomeia os campos.

/** Pessoa do grupo, como aparece em qualquer lista. */
export interface Participant {
  id: string;
  name: string;
}

/** Pessoa na tela de participar: mostra quem já sorteou, nunca quem tirou quem. */
export interface PublicParticipant extends Participant {
  hasDrawn: boolean;
}

/**
 * O combinado do presente, que todo mundo no grupo vê.
 *
 * suggestedValueCents vem em centavos, num inteiro (R$ 50,00 = 5000): o
 * backend guarda assim porque dinheiro em número de ponto flutuante acumula
 * erro de arredondamento. Nulo é o "Livre" da tela.
 *
 * exchangeDate fica como texto "AAAA-MM-DD", e não como Date, de propósito:
 * new Date("2026-12-24") é meia-noite em UTC, e num fuso a oeste (o nosso)
 * isso vira dia 23 na hora de mostrar. Dia é dia, sem horário e sem fuso.
 * Nulo é o grupo que ainda não marcou o dia.
 */
export interface GiftDeal {
  suggestedValueCents: number | null;
  exchangeDate: string | null;
}

/** Grupo recém-criado. O linkToken é o que vai na URL que se compartilha. */
export interface CreatedGroup extends GiftDeal {
  id: string;
  name: string;
  linkToken: string;
  createdAt: Date;
  participants: Participant[];
}

/** Grupo visto por quem tem o link. */
export interface Group extends GiftDeal {
  name: string;
  participants: PublicParticipant[];
}

/**
 * Resultado do sorteio. O resultToken é a única forma de rever isto depois,
 * então o navegador precisa guardá-lo — o backend só tem o hash dele.
 */
export interface Draw {
  friend: Participant;
  resultToken: string;
}

/** Resultado revisto: quem é a pessoa e quem ela tirou. */
export interface Result {
  participant: Participant;
  friend: Participant;
}
