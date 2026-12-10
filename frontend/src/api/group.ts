// As quatro rotas do amigo secreto, e a conversão do JSON da API para os
// modelos de src/types/group.ts. Um arquivo por entidade, como no backend.

import { request, requestJSON, resultTokenHeader } from "./client";
import type {
  CreatedGroup,
  Draw,
  Group,
  Participant,
  PublicParticipant,
  Result,
} from "../types/group";

const groups = "/api/v1/groups";

// --- O que vem da API, exatamente como vem (snake_case). Só este arquivo vê. ---

interface ParticipantWire {
  id: string;
  name: string;
}

interface PublicParticipantWire extends ParticipantWire {
  has_drawn: boolean;
}

interface CreatedGroupWire {
  id: string;
  name: string;
  link_token: string;
  suggested_value_cents: number | null;
  exchange_date: string | null;
  created_at: string;
  participants: ParticipantWire[];
}

interface GroupWire {
  name: string;
  suggested_value_cents: number | null;
  exchange_date: string | null;
  participants: PublicParticipantWire[];
}

interface DrawWire {
  friend: ParticipantWire;
  result_token: string;
}

interface ResultWire {
  participant: ParticipantWire;
  friend: ParticipantWire;
}

// --- As chamadas ---

/** O que a tela de criar o grupo junta antes de chamar a API. */
export interface NewGroup {
  name: string;
  participants: string[];
  /** Em centavos (R$ 50,00 = 5000). Ausente ou nulo é o "Livre" da tela. */
  suggestedValueCents?: number | null;
  /** "AAAA-MM-DD". Ausente ou nulo é grupo sem dia marcado. */
  exchangeDate?: string | null;
}

/**
 * Cria o grupo. De 3 a 30 participantes, nomes sem repetição e valor maior
 * que zero quando informado — a API recusa, e a mensagem dela já serve para
 * mostrar na tela.
 */
export async function createGroup(group: NewGroup): Promise<CreatedGroup> {
  const wire = await requestJSON<CreatedGroupWire>(groups, "POST", {
    name: group.name,
    participants: group.participants,
    suggested_value_cents: group.suggestedValueCents ?? null,
    exchange_date: group.exchangeDate ?? null,
  });

  return {
    id: wire.id,
    name: wire.name,
    linkToken: wire.link_token,
    suggestedValueCents: wire.suggested_value_cents,
    exchangeDate: wire.exchange_date,
    createdAt: new Date(wire.created_at),
    participants: wire.participants.map(toParticipant),
  };
}

/** Tela de participar: o nome do grupo e quem já sorteou. Nunca os pares. */
export async function getGroup(linkToken: string): Promise<Group> {
  const wire = await request<GroupWire>(`${groups}/${encodeURIComponent(linkToken)}`);

  return {
    name: wire.name,
    suggestedValueCents: wire.suggested_value_cents,
    exchangeDate: wire.exchange_date,
    participants: wire.participants.map(toPublicParticipant),
  };
}

/**
 * Sorteia para uma pessoa. Guarde o resultToken: é a única forma de rever o
 * resultado depois, e o backend não tem como devolvê-lo de novo.
 */
export async function drawFriend(linkToken: string, participantId: string): Promise<Draw> {
  const wire = await requestJSON<DrawWire>(
    `${groups}/${encodeURIComponent(linkToken)}/draw`,
    "POST",
    { participant_id: participantId },
  );

  return {
    friend: toParticipant(wire.friend),
    resultToken: wire.result_token,
  };
}

/** Rever o resultado. O token vai no header, não na URL. */
export async function getResult(linkToken: string, resultToken: string): Promise<Result> {
  const wire = await request<ResultWire>(`${groups}/${encodeURIComponent(linkToken)}/result`, {
    headers: { [resultTokenHeader]: resultToken },
  });

  return {
    participant: toParticipant(wire.participant),
    friend: toParticipant(wire.friend),
  };
}

// --- Conversões ---

function toParticipant(wire: ParticipantWire): Participant {
  return { id: wire.id, name: wire.name };
}

function toPublicParticipant(wire: PublicParticipantWire): PublicParticipant {
  return { id: wire.id, name: wire.name, hasDrawn: wire.has_drawn };
}
