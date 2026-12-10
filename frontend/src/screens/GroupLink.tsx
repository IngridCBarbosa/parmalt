// O link pronto: a tela que quem organizou vê depois de criar o sorteio.
//
// O grupo já existe no servidor quando esta tela abre. O token está no
// endereço de propósito — é a última rede de segurança se tudo o mais se
// perder, porque a API não tem como devolver o link de um grupo depois.
//
// O resumo e o "Você" vêm do state da navegação, ou do que ficou guardado
// neste navegador quando a pessoa recarrega a página.

import { useState } from "react";
import { Navigate, useLocation, useNavigate, useParams } from "react-router-dom";

import { Gift } from "../components/Gift";
import { Toast } from "../components/Toast";
import { TopBar } from "../components/TopBar";
import { Share } from "../components/icons";
import type { StoredGroup } from "../lib/createdStore";
import { readCreated } from "../lib/createdStore";
import { formatDay, formatValue } from "../lib/format";
import { linkPrefix, shareLink } from "../lib/linkToken";
import { useToast } from "../lib/useToast";
import type { Group } from "../types/group";

export function GroupLink() {
  const { token = "" } = useParams();
  const navigate = useNavigate();
  const location = useLocation();
  const fromNavigation = location.state as StoredGroup | null;

  // Lido uma vez: o que está guardado não muda enquanto a tela está aberta,
  // e reler a cada render faria a tela piscar à toa.
  const [group] = useState<StoredGroup | null>(() => fromNavigation ?? readCreated(token));

  const { toast, showToast } = useToast();
  const [copied, setCopied] = useState(false);

  async function copy(message: string) {
    try {
      await navigator.clipboard.writeText(shareLink(token));
      setCopied(true);
      showToast(message, "ok");
    } catch {
      // Navegador sem permissão para a área de transferência. O link está na
      // tela inteiro: dá para copiar com o dedo.
      showToast("Não consegui copiar. Toque e segure no link pra copiar.", "err");
    }
  }

  async function share() {
    if (group === null) {
      return;
    }

    // Compartilhar de verdade abre o WhatsApp, o Telegram, o que a pessoa
    // usa — que é para onde esse link vai. Sem isso, copiar já resolve.
    if (typeof navigator.share !== "function") {
      await copy("Link copiado. É só colar na conversa do grupo.");
      return;
    }

    try {
      await navigator.share({
        title: group.name,
        text: `Entra no nosso amigo secreto “${group.name}”:`,
        url: shareLink(token),
      });
    } catch (error) {
      // Fechar a folha de compartilhar não é erro, e não merece aviso.
      if (error instanceof DOMException && error.name === "AbortError") {
        return;
      }
      await copy("Link copiado. É só colar na conversa do grupo.");
    }
  }

  // Sem resumo e sem token não há tela: é alguém que digitou o endereço.
  if (group === null) {
    return <Navigate to="/novo" replace />;
  }

  const me = group.participants.find((person) => person.id === group.meId) ?? null;

  function drawMine() {
    if (group === null || me === null) {
      return;
    }

    // O grupo acabou de nascer, então ninguém sorteou ainda: dá para montar
    // a lista que a tela do sorteio espera sem mais uma ida à API. Se alguém
    // tiver sorteado nesse meio tempo, a API é quem manda — e um nome já
    // usado volta para a lista com o aviso de sempre.
    const fresh: Group = {
      name: group.name,
      suggestedValueCents: group.suggestedValueCents,
      exchangeDate: group.exchangeDate,
      participants: group.participants.map((person) => ({ ...person, hasDrawn: false })),
    };

    navigate(`/s/${token}/sortear`, {
      state: { participantId: me.id, participantName: me.name, group: fresh },
    });
  }

  const summary: [string, string][] = [
    ["Grupo", group.name],
    ["Participantes", `${String(group.participants.length)} pessoas`],
    ["Valor", formatValue(group.suggestedValueCents)],
    ["Troca", formatDay(group.exchangeDate)],
    ["Você", me?.name ?? "—"],
  ];

  return (
    <main className="tela com-barra" style={{ paddingTop: 84 }}>
      <TopBar title="COMPARTILHAR" backTo="/" />

      <div style={{ display: "flex", gap: 16, alignItems: "center" }}>
        <Gift mood="joy" size={84} />
        <div>
          <p className="pf" style={{ margin: 0, fontSize: 11, color: "var(--lima)" }}>
            TUDO PRONTO
          </p>
          <h2
            style={{
              margin: "6px 0 0",
              fontSize: 40,
              lineHeight: 1,
              letterSpacing: "-.04em",
              fontWeight: 700,
            }}
          >
            Link <span style={{ color: "var(--lima)" }}>pronto!</span>
          </h2>
        </div>
      </div>

      <p style={{ margin: "14px 0 0", fontSize: 15, lineHeight: 1.45, color: "var(--apagado)" }}>
        Mande o mesmo link pra todo mundo. Cada pessoa escolhe o próprio nome e vê só quem tirou.
      </p>

      <div
        style={{
          marginTop: 18,
          border: "2px dashed var(--lima)",
          borderRadius: 20,
          padding: 16,
          background: "var(--cartao-fundo)",
          display: "flex",
          flexDirection: "column",
          gap: 10,
        }}
      >
        <span className="pf" style={{ fontSize: 11, color: "var(--lima)" }}>
          LINK DO SORTEIO
        </span>
        <div style={{ display: "flex", gap: 10, alignItems: "center" }}>
          <span style={{ flex: 1, minWidth: 0, fontSize: 16, fontWeight: 600, lineHeight: 1.3 }}>
            <span style={{ color: "var(--apagado)" }}>{linkPrefix()}</span>
            <span style={{ color: "var(--texto)", wordBreak: "break-all" }}>{token}</span>
          </span>
          <button
            type="button"
            onClick={() => void copy("Link copiado!")}
            style={{
              flex: "none",
              height: 44,
              padding: "0 14px",
              borderRadius: 12,
              border: `2px solid ${copied ? "var(--lima)" : "var(--linha)"}`,
              background: copied ? "var(--lima)" : "var(--superficie)",
              color: copied ? "var(--ink)" : "var(--texto)",
              fontSize: 14,
              fontWeight: 700,
            }}
          >
            {copied ? "Copiado!" : "Copiar"}
          </button>
        </div>
      </div>

      <dl
        style={{
          margin: "14px 0 0",
          background: "var(--cartao)",
          border: "2px solid var(--linha)",
          borderRadius: 20,
          padding: "6px 16px",
        }}
      >
        {summary.map(([label, value], index) => (
          <div
            key={label}
            style={{
              display: "flex",
              justifyContent: "space-between",
              gap: 12,
              padding: "9px 0",
              borderBottom:
                index === summary.length - 1 ? "1px solid transparent" : "1px solid var(--linha)",
              fontSize: 15,
            }}
          >
            <dt style={{ color: "var(--apagado)" }}>{label}</dt>
            <dd style={{ margin: 0, fontWeight: 600, textAlign: "right" }}>{value}</dd>
          </div>
        ))}
      </dl>

      <div style={{ marginTop: "auto", paddingTop: 20, display: "flex", flexDirection: "column", gap: 10 }}>
        <button
          type="button"
          onClick={() => void share()}
          className="px"
          style={{
            height: 64,
            width: "100%",
            border: 0,
            background: "var(--lima)",
            color: "var(--ink)",
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            padding: "0 22px",
            fontSize: 18,
            fontWeight: 700,
          }}
        >
          Compartilhar link
          <Share size={20} />
        </button>

        <button
          type="button"
          onClick={() => {
            if (me === null) {
              navigate(`/s/${token}`);
              return;
            }
            drawMine();
          }}
          style={{
            height: 56,
            width: "100%",
            borderRadius: 18,
            border: "2px solid var(--linha-clara)",
            background: "var(--cartao)",
            color: "var(--texto)",
            fontSize: 16,
            fontWeight: 600,
          }}
        >
          Fazer o meu sorteio
        </button>
      </div>

      {toast !== null && <Toast message={toast} bottom={186} />}
    </main>
  );
}
