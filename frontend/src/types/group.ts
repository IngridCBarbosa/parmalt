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

/** Grupo recém-criado. O linkToken é o que vai na URL que se compartilha. */
export interface CreatedGroup {
  id: string;
  name: string;
  linkToken: string;
  createdAt: Date;
  participants: Participant[];
}

/** Grupo visto por quem tem o link. */
export interface Group {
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
