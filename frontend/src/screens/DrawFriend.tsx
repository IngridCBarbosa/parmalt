// Tela do sorteio: pede o sorteio à API e, enquanto ela responde, mostra a
// caixa chacoalhando e os nomes passando.
//
// A animação não é enfeite: o sorteio leva de 300 ms a vários segundos (o
// servidor do plano grátis dorme), e um resultado que aparece de supetão
// parece erro. Então os nomes rodam até a resposta chegar — e a barra de
// progresso nunca enche antes do tempo, porque isso seria mentira.
//
// Quem sorteia chega no state da navegação, não na URL: id de participante
// não é coisa de link que se compartilha. Sem esse state (recarregou a
// página, ou abriu o endereço na mão) a tela devolve a pessoa para a lista.

import { useEffect, useRef, useState } from "react";
import { Navigate, useLocation, useNavigate, useParams } from "react-router-dom";

import { ApiError, NetworkError } from "../api/client";
import { drawFriend } from "../api/group";
import { Gift } from "../components/Gift";
import { GroupNotFoundScreen, OfflineScreen, ServerErrorScreen } from "../components/GroupErrors";
import { saveResult } from "../lib/resultStore";
import type { Group } from "../types/group";

/** O que a tela de escolher o nome manda junto. */
interface DrawState {
  participantId: string;
  participantName: string;
  group: Group;
}

/** Quantos passos a animação tem antes de poder revelar. */
const totalTicks = 28;

/**
 * O mínimo de passos antes da revelação. Serve para o sorteio rápido: sem
 * isso a tela piscaria e ninguém veria a caixa chacoalhar.
 */
const revealTicks = 12;

/** Quanto tempo o nome sorteado fica na máquina antes de virar resultado. */
const revealHoldMs = 1_000;

type Problem = "notfound" | "offline" | "failed";

export function DrawFriend() {
  const { token = "" } = useParams();
  const navigate = useNavigate();
  const location = useLocation();
  const state = location.state as DrawState | null;

  const [tick, setTick] = useState(0);
  const [friendName, setFriendName] = useState<string | null>(null);
  const [savedOnDevice, setSavedOnDevice] = useState(true);
  const [problem, setProblem] = useState<Problem | null>(null);

  // A animação para quando a revelação começa, para a tela não ficar
  // trocando nomes atrás do nome que já saiu.
  const stopped = useRef(false);

  // Sortear não é idempotente: pedir duas vezes dá 409 na segunda. O React
  // em modo estrito monta, desmonta e monta cada efeito de novo durante o
  // desenvolvimento, de propósito, justamente para expor efeitos assim —
  // então o pedido fica marcado aqui e sai uma vez só.
  const asked = useRef(false);

  // Vale enquanto a tela está montada, e é religado a cada passagem do
  // efeito: sem isto a remontagem do modo estrito deixaria a resposta do
  // único pedido órfã, e o resultado nunca apareceria.
  const alive = useRef(true);

  const participantId = state?.participantId ?? "";
  const participantName = state?.participantName ?? "";

  // O sorteio em si: uma chamada, uma vez. É aqui que o result_token aparece,
  // e ele é gravado antes de qualquer navegação — perdê-lo é perder o acesso
  // ao resultado para sempre.
  useEffect(() => {
    alive.current = true;
    const release = () => {
      alive.current = false;
    };

    if (participantId === "" || asked.current) {
      return release;
    }
    asked.current = true;

    drawFriend(token, participantId)
      .then((draw) => {
        // Gravar vem antes de conferir se a tela ainda está aberta, e é
        // de propósito: o sorteio já aconteceu no servidor. Quem saiu da
        // tela no meio tem de encontrar o resultado guardado ao voltar —
        // sem isto, o único result_token que existe iria embora com a
        // tela, e esse nome nunca mais veria quem tirou.
        const saved = saveResult(token, {
          participantId,
          participantName,
          friendName: draw.friend.name,
          resultToken: draw.resultToken,
          drawnAt: new Date().toISOString(),
        });

        if (!alive.current) {
          return;
        }

        setSavedOnDevice(saved);
        setFriendName(draw.friend.name);
      })
      .catch((error: unknown) => {
        if (!alive.current) {
          return;
        }

        // 409 é o caso real de quem recarregou a tela no meio, ou de dois
        // celulares no mesmo nome: esse nome já sorteou. A lista é quem
        // explica isso, com o aviso do protótipo.
        if (error instanceof ApiError && error.status === 409) {
          navigate(`/s/${token}`, { replace: true, state: { takenName: participantName } });
          return;
        }
        if (error instanceof ApiError && error.status === 404) {
          setProblem("notfound");
          return;
        }
        if (error instanceof NetworkError) {
          setProblem("offline");
          return;
        }
        setProblem("failed");
      });

    return release;
  }, [token, participantId, participantName, navigate]);

  // Os passos da animação, cada um um pouco mais lento que o anterior, como
  // uma roleta perdendo força. Passado o total, segue no passo mais lento até
  // a API responder.
  useEffect(() => {
    let handle = 0;

    const schedule = (next: number) => {
      const eased = Math.min(next, totalTicks) / totalTicks;
      handle = window.setTimeout(
        () => {
          if (stopped.current) {
            return;
          }
          setTick(next);
          schedule(next + 1);
        },
        55 + eased ** 3 * 380,
      );
    };

    schedule(1);

    return () => window.clearTimeout(handle);
  }, []);

  const done = friendName !== null && tick >= revealTicks;

  // A revelação: o nome fica um instante na máquina e então vira a tela de
  // resultado. O grupo vai junto, já carregado, para o resultado não ter de
  // esperar outra chamada.
  useEffect(() => {
    if (!done) {
      return;
    }

    stopped.current = true;

    const handle = window.setTimeout(() => {
      navigate(`/s/${token}/resultado`, {
        replace: true,
        state: { group: state?.group ?? null, savedOnDevice, participantId },
      });
    }, revealHoldMs);

    return () => window.clearTimeout(handle);
  }, [done, navigate, token, state?.group, savedOnDevice, participantId]);

  if (state === null) {
    return <Navigate to={`/s/${token}`} replace />;
  }

  const goHome = () => navigate("/");
  const backToList = () => navigate(`/s/${token}`, { replace: true });

  if (problem === "notfound") {
    return (
      <GroupNotFoundScreen
        backTo={`/s/${token}`}
        onPasteAnother={() => navigate("/entrar")}
        onHome={goHome}
      />
    );
  }
  if (problem === "offline") {
    return <OfflineScreen backTo={`/s/${token}`} onRetry={backToList} onHome={goHome} />;
  }
  if (problem === "failed") {
    return <ServerErrorScreen backTo={`/s/${token}`} onRetry={backToList} onHome={goHome} />;
  }

  const others = state.group.participants
    .filter((person) => person.id !== participantId)
    .map((person) => person.name);
  const wheel = others.length > 0 ? others : [participantName];
  const at = tick % wheel.length;

  // Enquanto o sorteio não voltou, a barra fica em 92%: cheia antes da
  // resposta seria promessa falsa.
  const progress = done ? 1 : Math.min(tick / totalTicks, 0.92);
  const filled = Math.round(progress * 12);

  const message = done
    ? "Saiu!"
    : tick < 10
      ? "Misturando os papeizinhos…"
      : tick < 20
        ? "Chacoalhando a caixa…"
        : "Quase lá…";

  return (
    // Esta é a única tela sem a barra do topo, como no protótipo: no meio
    // do sorteio não existe "voltar". O sorteio não tem desfazer, e sair
    // daqui não cancela o que o servidor já fez.
    <main className="tela" style={{ alignItems: "center", paddingTop: 76, paddingBottom: 44 }}>
      <p className="pf" style={{ margin: 0, fontSize: 15, color: "var(--lima)" }}>
        SORTEANDO
        <span className="blink">_</span>
      </p>
      <p aria-live="polite" style={{ margin: "8px 0 0", fontSize: 15, color: "var(--apagado)" }}>
        {message}
      </p>

      <div className={done ? "bob" : "shake"} style={{ marginTop: 36 }}>
        <Gift mood={done ? "joy" : "wow"} size={160} />
      </div>

      <div
        className="px"
        style={{
          marginTop: 32,
          width: "100%",
          background: "var(--lima)",
          padding: 4,
          boxSizing: "border-box",
          flex: "none",
        }}
      >
        <div
          className="px"
          style={{
            background: "var(--fundo)",
            height: 150,
            display: "flex",
            flexDirection: "column",
            alignItems: "center",
            justifyContent: "center",
            gap: 6,
            overflow: "hidden",
          }}
        >
          <span aria-hidden="true" style={{ fontSize: 18, fontWeight: 600, color: "#4a5042" }}>
            {done ? "" : (wheel[(at + wheel.length - 1) % wheel.length] ?? "")}
          </span>
          <span
            aria-live="polite"
            style={{
              fontSize: 44,
              lineHeight: 1.05,
              fontWeight: 700,
              letterSpacing: "-.03em",
              color: done ? "var(--lima)" : "var(--texto)",
            }}
          >
            {done ? friendName : (wheel[at] ?? "")}
          </span>
          <span aria-hidden="true" style={{ fontSize: 18, fontWeight: 600, color: "#4a5042" }}>
            {done ? "" : (wheel[(at + 1) % wheel.length] ?? "")}
          </span>
        </div>
      </div>

      <div
        role="progressbar"
        aria-label="Progresso do sorteio"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={Math.round(progress * 100)}
        style={{ marginTop: 28, display: "flex", gap: 6 }}
      >
        {Array.from({ length: 12 }, (_, index) => (
          <div
            key={index}
            style={{
              width: 20,
              height: 20,
              background: index < filled ? "var(--lima)" : "#23261e",
            }}
          />
        ))}
      </div>

      <p className="pf" style={{ margin: "auto 0 0", fontSize: 11, color: "var(--apagado)" }}>
        NÃO FECHE O APP
      </p>
    </main>
  );
}
