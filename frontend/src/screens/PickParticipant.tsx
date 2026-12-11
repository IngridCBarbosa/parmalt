// Tela de escolher o próprio nome, aberta pelo link do sorteio.
//
// É a tela que todo mundo do grupo abre, e a única coisa que ela sabe é o
// link_token: a API devolve os nomes e quem já sorteou, nunca os pares.

import { useEffect, useState } from "react";
import { useLocation, useNavigate, useParams } from "react-router-dom";

import { ApiError, NetworkError } from "../api/client";
import { getGroup } from "../api/group";
import { ConfirmSheet } from "../components/ConfirmSheet";
import { Gift } from "../components/Gift";
import {
  AllDoneScreen,
  GroupNotFoundScreen,
  OfflineScreen,
  ServerErrorScreen,
} from "../components/GroupErrors";
import { Toast } from "../components/Toast";
import { TopBar } from "../components/TopBar";
import { ArrowRight, Check, GiftSmall } from "../components/icons";
import { formatDay, formatValue } from "../lib/format";
import type { StoredResult } from "../lib/resultStore";
import { readResults } from "../lib/resultStore";
import { useToast } from "../lib/useToast";
import type { Group } from "../types/group";

/** Em que ponto a tela está. O "todo mundo já sorteou" sai do grupo lido. */
type Status = "loading" | "ready" | "notfound" | "offline" | "failed";

/** O aviso que a tela anterior mandou junto, se mandou algum. */
function messageFrom(sent: { takenName?: string; staleFor?: string } | null): string | undefined {
  if (sent?.takenName !== undefined) {
    return `${sent.takenName} já fez o sorteio. Se é você, fale com quem organizou.`;
  }
  if (sent?.staleFor !== undefined) {
    return `O resultado de ${sent.staleFor} não vale mais neste sorteio.`;
  }
  return undefined;
}

/** Qual tela de erro cada falha pede. */
function statusFor(error: unknown): Status {
  if (error instanceof ApiError && error.status === 404) {
    return "notfound";
  }
  if (error instanceof NetworkError) {
    return "offline";
  }
  return "failed";
}

export function PickParticipant() {
  const { token = "" } = useParams();
  const navigate = useNavigate();
  const location = useLocation();

  // Duas telas devolvem a pessoa para cá com um recado: a do sorteio quando
  // a API diz que esse nome já sorteou (409), e a do resultado quando o
  // token guardado aqui não vale mais. Os dois já nascem como aviso.
  const sent = location.state as { takenName?: string; staleFor?: string } | null;
  const { toast, showToast, hideToast } = useToast(messageFrom(sent));

  // O que este celular guarda deste sorteio. Lido uma vez: quem sorteia sai
  // desta tela para sortear, e volta por ela de novo.
  const [mine] = useState<StoredResult[]>(() => readResults(token));

  const [status, setStatus] = useState<Status>("loading");
  const [group, setGroup] = useState<Group | null>(null);
  const [pickedId, setPickedId] = useState<string | null>(null);
  const [confirming, setConfirming] = useState(false);
  // Trocar este número é o que manda buscar de novo.
  const [attempt, setAttempt] = useState(0);

  // Busca o grupo ao abrir, e outra vez a cada tentativa. A lista de quem já
  // sorteou envelhece, então quem volta ao link vê o estado de agora.
  useEffect(() => {
    let current = true;

    getGroup(token)
      .then((loaded) => {
        if (!current) {
          return;
        }
        setGroup(loaded);
        setStatus("ready");
      })
      .catch((error: unknown) => {
        if (!current) {
          return;
        }
        setStatus(statusFor(error));
      });

    // Sair da tela, ou trocar de link, descarta a resposta que estiver
    // vindo: sem isto uma resposta atrasada sobrescreveria a lista nova.
    return () => {
      current = false;
    };
  }, [token, attempt]);

  const goHome = () => navigate("/");
  const goPasteAnother = () => navigate("/entrar");

  if (status === "notfound") {
    return (
      <GroupNotFoundScreen backTo="/entrar" onPasteAnother={goPasteAnother} onHome={goHome} />
    );
  }
  // Tentar de novo volta para a espera e refaz a busca.
  const retry = () => {
    setStatus("loading");
    setAttempt((n) => n + 1);
  };

  if (status === "offline") {
    return <OfflineScreen backTo="/entrar" onRetry={retry} onHome={goHome} />;
  }
  if (status === "failed") {
    return <ServerErrorScreen backTo="/entrar" onRetry={retry} onHome={goHome} />;
  }

  if (status === "loading" || group === null) {
    return (
      <main className="tela com-barra" style={{ paddingTop: 84 }}>
        <TopBar title="QUEM É VOCÊ" step="2/3" backTo="/entrar" />
        <div
          style={{
            flex: 1,
            display: "flex",
            flexDirection: "column",
            alignItems: "center",
            justifyContent: "center",
            gap: 24,
            textAlign: "center",
          }}
        >
          <Gift mood="sus" size={120} className="bob" />
          <p className="pf" style={{ margin: 0, fontSize: 13, color: "var(--lima)" }}>
            ABRINDO O SORTEIO
            <span className="blink">_</span>
          </p>
          <p style={{ margin: 0, fontSize: 14, color: "var(--apagado)", maxWidth: 260 }}>
            A primeira abertura pode levar alguns segundos: o servidor acorda quando alguém chama.
          </p>
        </div>
      </main>
    );
  }

  const people = group.participants;
  const taken = people.filter((p) => p.hasDrawn).length;

  // Grupo em que todo mundo já sorteou não tem o que oferecer a quem chega
  // agora — a menos que quem chega seja alguém que sorteou aqui mesmo e só
  // quer rever o resultado. Aí a lista continua, com o nome para tocar.
  if (people.length > 0 && taken === people.length && mine.length === 0) {
    return (
      <AllDoneScreen
        backTo="/entrar"
        groupName={group.name}
        onPasteAnother={goPasteAnother}
        onHome={goHome}
      />
    );
  }

  const picked = people.find((p) => p.id === pickedId) ?? null;

  /** Os resultados guardados aqui, por pessoa, para achar no toque. */
  const saved = new Map(mine.map((result) => [result.participantId, result]));

  /**
   * Rever o resultado de quem sorteou neste celular. O grupo vai junto, já
   * carregado, e o id diz qual dos resultados guardados é para mostrar.
   */
  const review = (result: StoredResult) => {
    navigate(`/s/${token}/resultado`, {
      state: { group, participantId: result.participantId },
    });
  };

  return (
    // "lista" trava a altura na tela: num grupo de 30, os nomes rolam por
    // dentro em vez de empurrar o botão de sortear para fora — e para fora
    // seria sumir, porque a .tela corta o que passa.
    <main className="tela com-barra lista" style={{ paddingTop: 84 }}>
      <TopBar title="QUEM É VOCÊ" step="2/3" backTo="/entrar" />

      <div
        style={{
          background: "var(--cartao)",
          border: "2px solid var(--linha)",
          borderRadius: 22,
          padding: "16px 18px",
          display: "flex",
          flexDirection: "column",
          gap: 8,
          flex: "none",
        }}
      >
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
          <span className="pf" style={{ fontSize: 11, color: "var(--lima)" }}>
            GRUPO
          </span>
          <span style={{ fontSize: 13, color: "var(--apagado)" }}>
            {taken} de {people.length} já sortearam
          </span>
        </div>

        <div style={{ fontSize: 22, fontWeight: 700, letterSpacing: "-.02em", lineHeight: 1.15 }}>
          {group.name}
        </div>

        <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
          {[
            ["Valor", formatValue(group.suggestedValueCents)],
            ["Troca", formatDay(group.exchangeDate)],
          ].map(([label, value]) => (
            <span
              key={label}
              style={{
                fontSize: 13,
                padding: "6px 10px",
                borderRadius: 999,
                background: "var(--superficie)",
                color: "var(--apagado)",
              }}
            >
              {label} <b style={{ color: "var(--texto)", fontWeight: 600 }}>{value}</b>
            </span>
          ))}
        </div>
      </div>

      {mine.length > 0 && (
        <div
          style={{
            marginTop: 14,
            border: "2px solid var(--lima)",
            borderRadius: 18,
            background: "var(--cartao-fundo)",
            padding: "14px 16px",
            display: "flex",
            flexDirection: "column",
            gap: 10,
            flex: "none",
          }}
        >
          <span className="pf" style={{ fontSize: 11, color: "var(--lima)" }}>
            JÁ SORTEARAM NESTE CELULAR
          </span>

          {mine.length === 1 && mine[0] !== undefined ? (
            <>
              <p style={{ margin: 0, fontSize: 14, lineHeight: 1.4, color: "var(--texto-suave)" }}>
                <b style={{ fontWeight: 700 }}>{mine[0].participantName}</b> já tirou o amigo
                secreto aqui.
              </p>
              <button
                type="button"
                onClick={() => {
                  const first = mine[0];
                  if (first !== undefined) {
                    review(first);
                  }
                }}
                style={{
                  height: 48,
                  borderRadius: 14,
                  border: "2px solid var(--lima)",
                  background: "var(--lima)",
                  color: "var(--ink)",
                  fontSize: 15,
                  fontWeight: 700,
                }}
              >
                Ver quem {mine[0].participantName} tirou
              </button>
            </>
          ) : (
            <p style={{ margin: 0, fontSize: 14, lineHeight: 1.4, color: "var(--texto-suave)" }}>
              Este celular guarda o resultado de{" "}
              <b style={{ fontWeight: 700 }}>
                {mine.map((result) => result.participantName).join(", ")}
              </b>
              . Toque no nome pra rever.
            </p>
          )}
        </div>
      )}

      <h2
        style={{
          margin: "22px 0 0",
          fontSize: 32,
          lineHeight: 1,
          letterSpacing: "-.04em",
          fontWeight: 700,
        }}
      >
        Quem é <span style={{ color: "var(--lima)" }}>você?</span>
      </h2>
      <p style={{ margin: "8px 0 0", fontSize: 15, lineHeight: 1.45, color: "var(--apagado)" }}>
        Toque no seu nome. Depois do sorteio ele fica bloqueado.
      </p>

      <div style={{ flex: 1, minHeight: 0, overflowY: "auto", marginTop: 16 }}>
        <div
          style={{
            display: "grid",
            gridTemplateColumns: "repeat(2, minmax(0, 1fr))",
            gap: 10,
          }}
        >
          {people.map((person) => {
            const chosen = person.id === pickedId;
            // Nome que sorteou neste celular: dá para rever, e por isso não
            // fica apagado como os outros que já sortearam.
            const reviewable = saved.get(person.id);
            const locked = person.hasDrawn && reviewable === undefined;

            return (
              <button
                key={person.id}
                type="button"
                aria-pressed={chosen}
                onClick={() => {
                  if (reviewable !== undefined) {
                    review(reviewable);
                    return;
                  }
                  // Nome tomado não é erro de formulário: não há o que
                  // consertar no campo, só o que explicar.
                  if (person.hasDrawn) {
                    showToast(
                      `${person.name} já fez o sorteio. Se é você, fale com quem organizou.`,
                      "err",
                    );
                    return;
                  }
                  setPickedId(person.id);
                }}
                style={{
                  height: 52,
                  borderRadius: 14,
                  border: `2px ${locked ? "dashed" : "solid"} ${
                    chosen || reviewable !== undefined
                      ? "var(--lima)"
                      : locked
                        ? "var(--linha-clara)"
                        : "var(--linha)"
                  }`,
                  background: chosen ? "var(--lima)" : locked ? "transparent" : "var(--cartao)",
                  color: chosen ? "var(--ink)" : locked ? "#8a9180" : "var(--texto)",
                  display: "flex",
                  alignItems: "center",
                  justifyContent: "space-between",
                  gap: 6,
                  padding: "0 12px 0 14px",
                  fontSize: 16,
                  fontWeight: 600,
                  textAlign: "left",
                }}
              >
                <span
                  style={{ overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}
                >
                  {person.name}
                </span>

                {chosen && <Check size={16} />}

                {reviewable !== undefined && (
                  <span
                    className="pf"
                    style={{
                      fontSize: 9,
                      color: "var(--lima)",
                      display: "flex",
                      gap: 4,
                      alignItems: "center",
                      flex: "none",
                    }}
                  >
                    <GiftSmall size={10} />
                    VER
                  </span>
                )}

                {locked && (
                  <span
                    className="pf"
                    style={{
                      fontSize: 9,
                      display: "flex",
                      gap: 4,
                      alignItems: "center",
                      flex: "none",
                    }}
                  >
                    <GiftSmall size={10} />
                    JÁ FOI
                  </span>
                )}
              </button>
            );
          })}
        </div>

        <p
          style={{
            margin: "16px 0 0",
            fontSize: 13,
            lineHeight: 1.4,
            color: "var(--apagado)",
            textAlign: "center",
          }}
        >
          Não achou seu nome? Fale com quem organizou.
        </p>
      </div>

      <button
        type="button"
        onClick={() => {
          // O aviso de nome tomado sai de cena junto com a abertura da
          // folha, como no protótipo: um recado de cada vez.
          hideToast();
          setConfirming(true);
        }}
        disabled={picked === null}
        className="px"
        style={{
          marginTop: 16,
          height: 64,
          width: "100%",
          border: 0,
          background: "var(--lima)",
          color: "var(--ink)",
          opacity: picked === null ? 0.4 : 1,
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          padding: "0 22px",
          fontSize: 18,
          fontWeight: 700,
          flex: "none",
        }}
      >
        Sortear meu amigo
        <ArrowRight size={20} />
      </button>

      {toast !== null && <Toast message={toast} />}

      {confirming && picked !== null && (
        <ConfirmSheet
          name={picked.name}
          onCancel={() => setConfirming(false)}
          onConfirm={() => {
            // O sorteio em si é da tela seguinte: ela chama POST /draw e
            // mostra a caixa chacoalhando enquanto a API responde. Quem
            // sorteia vai no estado da navegação, não na URL — id de
            // participante não é coisa de link compartilhado.
            navigate(`/s/${token}/sortear`, {
              state: {
                participantId: picked.id,
                participantName: picked.name,
                // O grupo vai junto: a tela do sorteio precisa dos outros
                // nomes para a máquina, e a do resultado do nome, valor e
                // data. Sem isto as duas buscariam de novo o que já temos.
                group,
              },
            });
          }}
        />
      )}
    </main>
  );
}
