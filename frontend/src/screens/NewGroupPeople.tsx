// Segundo passo de criar: quem vai participar.
//
// É aqui que o grupo nasce. O "Gerar link" junta o que foi digitado nos dois
// passos e faz a única chamada de criação — de 3 a 30 pessoas, sem nome
// repetido, e com quem organiza marcado na lista.
//
// Marcar "Sou eu" não é enfeite: é o que permite ao organizador sortear
// direto da tela do link, sem ter que achar o próprio nome de novo.

import { useEffect, useRef, useState } from "react";
import { Navigate, useNavigate } from "react-router-dom";

import { ApiError, NetworkError } from "../api/client";
import { createGroup } from "../api/group";
import { Gift } from "../components/Gift";
import { TopBar } from "../components/TopBar";
import { Wrapping } from "../components/Wrapping";
import { Alert, Close, Plus, Sparkle } from "../components/icons";
import type { StoredGroup } from "../lib/createdStore";
import { saveCreated } from "../lib/createdStore";
import {
  draftValueCents,
  maxNameLength,
  maxPeople,
  minPeople,
  newPersonId,
  normalizePersonName,
  sameName,
  useNewGroupDraft,
} from "../lib/newGroup";

/** As cores das iniciais, na ordem do protótipo. */
const initialColors = ["#c8f53a", "#ff8c78", "#7ccbff", "#ffc24b", "#c9a7ff", "#f1f5e6"];

/**
 * O mínimo que a tela de embrulhar fica no ar. A API local responde em
 * milissegundos, e uma tela que pisca assusta mais do que uma que espera.
 */
const minWrapMs = 1_300;

export function NewGroupPeople() {
  const navigate = useNavigate();
  const { draft, patch } = useNewGroupDraft();

  const [typed, setTyped] = useState("");
  const [peopleError, setPeopleError] = useState("");
  const [meError, setMeError] = useState(false);
  const [creating, setCreating] = useState(false);
  const [createError, setCreateError] = useState("");
  const [created, setCreated] = useState<StoredGroup | null>(null);
  const [waited, setWaited] = useState(false);

  const nameInput = useRef<HTMLInputElement>(null);

  // Criar grupo não é idempotente: dois toques no botão são dois sorteios.
  // O estado de React chega tarde demais para segurar o segundo toque.
  const sending = useRef(false);

  // A espera mínima da tela de embrulhar.
  useEffect(() => {
    if (!creating) {
      return;
    }
    const handle = window.setTimeout(() => setWaited(true), minWrapMs);
    return () => window.clearTimeout(handle);
  }, [creating]);

  // Pronto dos dois lados — grupo criado e tempo cumprido — segue para o
  // link. replace: voltar daqui não pode cair no formulário de novo.
  useEffect(() => {
    if (created === null || !waited) {
      return;
    }
    navigate(`/novo/link/${created.linkToken}`, { replace: true, state: created });
  }, [created, waited, navigate]);

  function addPerson() {
    const name = normalizePersonName(typed);

    if (name === "") {
      setPeopleError("Digite um nome antes de adicionar.");
      return;
    }
    if (name.length > maxNameLength) {
      setPeopleError(`Nome muito longo. Use até ${String(maxNameLength)} letras.`);
      return;
    }
    // A mensagem cita o nome que já está na lista, e não o que foi digitado:
    // quem digitou "ANA" precisa procurar a "Ana" que está lá.
    const repeated = draft.people.find((person) => sameName(person.name, name));
    if (repeated !== undefined) {
      setPeopleError(`Já tem “${repeated.name}” na lista. Use sobrenome ou apelido pra diferenciar.`);
      return;
    }
    if (draft.people.length >= maxPeople) {
      setPeopleError(`Limite de ${String(maxPeople)} pessoas por sorteio.`);
      return;
    }

    patch({ people: [...draft.people, { id: newPersonId(), name }] });
    setTyped("");
    setPeopleError("");
    // De volta ao campo: quem está montando a lista digita vários nomes
    // seguidos, e no celular isso mantém o teclado aberto.
    nameInput.current?.focus();
  }

  function removePerson(id: string) {
    patch({
      people: draft.people.filter((person) => person.id !== id),
      meId: draft.meId === id ? null : draft.meId,
    });
  }

  function toggleMe(id: string) {
    patch({ meId: draft.meId === id ? null : id });
    setMeError(false);
  }

  async function generate() {
    if (sending.current) {
      return;
    }
    if (draft.people.length < minPeople) {
      return;
    }
    if (draft.meId === null) {
      setMeError(true);
      return;
    }

    sending.current = true;
    setMeError(false);
    setCreateError("");
    setCreating(true);
    setWaited(false);

    try {
      const group = await createGroup({
        name: draft.name.trim(),
        participants: draft.people.map((person) => person.name),
        suggestedValueCents: draftValueCents(draft),
        exchangeDate: draft.exchangeDate === "" ? null : draft.exchangeDate,
      });

      // Quem é quem muda de id: o do rascunho era só da tela, o da API é o
      // que vale. A posição na lista é a mesma, e é por ela que se acha o
      // participante de quem organizou.
      const mine = draft.people.findIndex((person) => person.id === draft.meId);
      const stored: StoredGroup = {
        linkToken: group.linkToken,
        name: group.name,
        suggestedValueCents: group.suggestedValueCents,
        exchangeDate: group.exchangeDate,
        participants: group.participants.map((person) => ({ id: person.id, name: person.name })),
        meId: group.participants[mine]?.id ?? null,
      };

      // Gravar antes de navegar: o grupo já existe no servidor, e o resumo
      // com "quem é você" não vem de lugar nenhum se esta tela se perder.
      saveCreated(stored);
      setCreated(stored);
    } catch (error) {
      sending.current = false;
      setCreating(false);
      setCreateError(failureMessage(error));
    }
  }

  // Recarregar a página aqui perde o rascunho: sem nome de grupo não há o que
  // mostrar, e o passo 1 é onde a pessoa recomeça.
  if (draft.name.trim() === "") {
    return <Navigate to="/novo" replace />;
  }

  if (creating) {
    return <Wrapping />;
  }

  const count = draft.people.length;
  const missing = minPeople - count;
  const enough = count >= minPeople;
  const invalid = peopleError !== "";

  return (
    // "lista" trava a altura na tela: com 30 pessoas a lista rola por
    // dentro, e o "Gerar link" continua à mão no rodapé.
    <main className="tela com-barra lista">
      <TopBar title="NOVO SORTEIO" step="2/2" backTo="/novo" />

      <h2 style={{ margin: 0, fontSize: 32, lineHeight: 1, letterSpacing: "-.04em", fontWeight: 700 }}>
        Quem vai <span style={{ color: "var(--lima)" }}>participar?</span>
      </h2>
      <p style={{ margin: "10px 0 0", fontSize: 15, lineHeight: 1.45, color: "var(--apagado)" }}>
        Adicione os nomes e marque quem é você.
      </p>

      <form
        onSubmit={(event) => {
          event.preventDefault();
          addPerson();
        }}
      >
        <label
          htmlFor="nome-pessoa"
          className="pf"
          style={{ display: "block", marginTop: 20, fontSize: 11, color: "var(--lima)" }}
        >
          NOVO PARTICIPANTE
        </label>

        <div style={{ display: "flex", gap: 8, marginTop: 8 }}>
          <input
            id="nome-pessoa"
            ref={nameInput}
            value={typed}
            onChange={(event) => {
              setTyped(event.target.value);
              setPeopleError("");
            }}
            placeholder="Nome ou apelido"
            autoComplete="off"
            aria-invalid={invalid}
            aria-describedby={invalid ? "pessoa-erro" : undefined}
            style={{
              flex: 1,
              minWidth: 0,
              height: 56,
              boxSizing: "border-box",
              borderRadius: 14,
              border: `2px solid ${invalid ? "var(--coral)" : "var(--linha)"}`,
              background: "var(--cartao)",
              color: "var(--texto)",
              padding: "0 14px",
              fontSize: 16,
            }}
          />
          <button
            type="submit"
            aria-label="Adicionar pessoa"
            className="px"
            style={{
              width: 56,
              height: 56,
              border: 0,
              background: "var(--lima)",
              color: "var(--ink)",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
              padding: 0,
            }}
          >
            <Plus size={20} />
          </button>
        </div>

        {invalid && (
          <div
            id="pessoa-erro"
            role="alert"
            style={{
              display: "flex",
              gap: 8,
              marginTop: 8,
              color: "var(--coral-clara)",
              fontSize: 14,
              lineHeight: 1.4,
            }}
          >
            <Alert size={14} style={{ flex: "none", marginTop: 2 }} />
            <span>{peopleError}</span>
          </div>
        )}
      </form>

      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          marginTop: 18,
        }}
      >
        <span className="pf" style={{ fontSize: 12 }}>
          {count === 1 ? "1 PESSOA" : `${String(count)} PESSOAS`}
        </span>
        <span style={{ fontSize: 13, color: "var(--apagado)" }}>
          mínimo {minPeople} · máximo {maxPeople}
        </span>
      </div>

      <ul
        style={{
          flex: 1,
          minHeight: 0,
          overflowY: "auto",
          margin: "10px 0 0",
          padding: 0,
          listStyle: "none",
          display: "flex",
          flexDirection: "column",
          gap: 8,
        }}
      >
        {count === 0 && (
          <li
            style={{
              border: "2px dashed var(--linha)",
              borderRadius: 20,
              padding: 18,
              display: "flex",
              gap: 14,
              alignItems: "center",
            }}
          >
            <Gift mood="sus" size={56} />
            <p style={{ margin: 0, fontSize: 14, lineHeight: 1.4, color: "var(--apagado)" }}>
              Ninguém na lista ainda. Comece por você!
            </p>
          </li>
        )}

        {draft.people.map((person, index) => {
          const isMe = draft.meId === person.id;
          return (
            <li
              key={person.id}
              style={{
                flex: "none",
                display: "flex",
                alignItems: "center",
                gap: 12,
                height: 56,
                padding: "0 4px 0 10px",
                borderRadius: 16,
                background: "var(--cartao)",
                border: `2px solid ${isMe ? "var(--lima)" : "var(--linha)"}`,
              }}
            >
              <span
                className="pf px"
                aria-hidden="true"
                style={{
                  flex: "none",
                  width: 32,
                  height: 32,
                  display: "flex",
                  alignItems: "center",
                  justifyContent: "center",
                  background: initialColors[index % initialColors.length],
                  color: "var(--ink)",
                  fontSize: 14,
                  fontWeight: 700,
                }}
              >
                {person.name.charAt(0).toUpperCase()}
              </span>

              <span
                style={{
                  flex: 1,
                  minWidth: 0,
                  fontSize: 16,
                  fontWeight: 600,
                  overflow: "hidden",
                  textOverflow: "ellipsis",
                  whiteSpace: "nowrap",
                }}
              >
                {person.name}
              </span>

              <button
                type="button"
                onClick={() => toggleMe(person.id)}
                aria-pressed={isMe}
                aria-label={isMe ? `${person.name} é você` : `Marcar ${person.name} como você`}
                style={{
                  flex: "none",
                  height: 34,
                  padding: "0 12px",
                  borderRadius: 999,
                  border: `2px solid ${isMe ? "var(--lima)" : "var(--linha-clara)"}`,
                  background: isMe ? "var(--lima)" : "transparent",
                  color: isMe ? "var(--ink)" : "var(--texto)",
                  fontSize: 13,
                  fontWeight: 700,
                }}
              >
                {isMe ? "Você ✓" : "Sou eu"}
              </button>

              <button
                type="button"
                onClick={() => removePerson(person.id)}
                aria-label={`Remover ${person.name}`}
                style={{
                  flex: "none",
                  width: 44,
                  height: 44,
                  border: 0,
                  background: "transparent",
                  color: "var(--apagado)",
                  display: "flex",
                  alignItems: "center",
                  justifyContent: "center",
                  padding: 0,
                }}
              >
                <Close size={12} />
              </button>
            </li>
          );
        })}
      </ul>

      {meError && (
        <div
          role="alert"
          className="px"
          style={{
            marginTop: 12,
            background: "var(--coral)",
            color: "var(--ink)",
            padding: "12px 14px",
            fontSize: 14,
            fontWeight: 600,
            lineHeight: 1.35,
            display: "flex",
            gap: 10,
            alignItems: "center",
          }}
        >
          <Alert size={16} style={{ flex: "none" }} />
          Toque em “Sou eu” no seu nome antes de gerar o link.
        </div>
      )}

      {createError !== "" && (
        <div
          role="alert"
          className="px"
          style={{
            marginTop: 12,
            background: "var(--coral)",
            color: "var(--ink)",
            padding: "12px 14px",
            fontSize: 14,
            fontWeight: 600,
            lineHeight: 1.35,
            display: "flex",
            gap: 10,
            alignItems: "center",
          }}
        >
          <Alert size={16} style={{ flex: "none" }} />
          {createError}
        </div>
      )}

      {!enough && (
        <p style={{ margin: "12px 0 0", fontSize: 13, color: "var(--apagado)", textAlign: "center" }}>
          {missing === 1 ? "Falta 1 pessoa pra poder sortear" : `Faltam ${String(missing)} pessoas pra poder sortear`}
        </p>
      )}

      <button
        type="button"
        onClick={() => void generate()}
        disabled={!enough}
        className="px"
        style={{
          marginTop: 12,
          height: 64,
          width: "100%",
          flex: "none",
          border: 0,
          background: "var(--lima)",
          color: "var(--ink)",
          opacity: enough ? 1 : 0.4,
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          padding: "0 22px",
          fontSize: 18,
          fontWeight: 700,
        }}
      >
        Gerar link
        <Sparkle size={20} />
      </button>
    </main>
  );
}

/** O que dizer quando a criação falha. A mensagem da API é em inglês. */
function failureMessage(error: unknown): string {
  if (error instanceof NetworkError) {
    return "Sem internet. Confira a conexão e toque em “Gerar link” de novo.";
  }
  if (error instanceof ApiError && error.status === 400) {
    return "O servidor recusou os dados do grupo. Confira os nomes e tente de novo.";
  }
  return "Não deu pra criar o sorteio agora. Tente de novo em instantes.";
}
