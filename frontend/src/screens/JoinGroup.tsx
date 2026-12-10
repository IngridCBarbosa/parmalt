// Tela de participar: a pessoa cola o link que recebeu e entra no sorteio.
//
// O link é conferido aqui, contra a API, antes de navegar. É de propósito: um
// link quebrado tem de dar erro nesta tela, onde o campo de colar está à mão,
// e não numa tela de lista vazia.

import { useState } from "react";
import { useNavigate } from "react-router-dom";

import { ApiError, NetworkError } from "../api/client";
import { getGroup } from "../api/group";
import { Gift } from "../components/Gift";
import { ErrorScreen } from "../components/ErrorScreen";
import { TopBar } from "../components/TopBar";
import { Alert, ArrowRight, Paste } from "../components/icons";
import { extractLinkToken, linkPrefix } from "../lib/linkToken";

/**
 * O que a tela está mostrando. Os três erros são telas inteiras no protótipo,
 * e aparecem no lugar do formulário.
 */
type Status = "form" | "checking" | "notfound" | "alldone" | "offline";

export function JoinGroup() {
  const navigate = useNavigate();

  const [link, setLink] = useState("");
  const [linkError, setLinkError] = useState("");
  const [status, setStatus] = useState<Status>("form");
  const [groupName, setGroupName] = useState("");

  // Volta ao formulário com o campo limpo: é o "Colar outro link" dos erros.
  function startOver() {
    setLink("");
    setLinkError("");
    setGroupName("");
    setStatus("form");
  }

  async function pasteFromClipboard() {
    try {
      const text = await navigator.clipboard.readText();
      setLink(text);
      setLinkError("");
    } catch {
      // Firefox e qualquer navegador sem permissão recusam ler a área de
      // transferência. Não é erro da pessoa: é só dizer o outro caminho.
      setLinkError("Não consegui ler o que você copiou. Cole no campo com o dedo.");
    }
  }

  async function submit() {
    if (status === "checking") {
      return;
    }

    if (link.trim() === "") {
      setLinkError("Cole o link do sorteio pra continuar.");
      return;
    }

    const token = extractLinkToken(link);
    if (token === null) {
      setLinkError(`Esse link não parece de um sorteio. Ele começa com ${linkPrefix()}`);
      return;
    }

    setLinkError("");
    setStatus("checking");

    try {
      const group = await getGroup(token);

      // Grupo em que todo mundo já sorteou não tem o que oferecer a quem
      // chega agora: a tela de escolher o nome estaria toda bloqueada.
      if (group.participants.length > 0 && group.participants.every((p) => p.hasDrawn)) {
        setGroupName(group.name);
        setStatus("alldone");
        return;
      }

      navigate(`/s/${token}`);
    } catch (error) {
      if (error instanceof ApiError && error.status === 404) {
        setStatus("notfound");
        return;
      }
      if (error instanceof NetworkError) {
        setStatus("offline");
        return;
      }

      // Qualquer outra falha é nossa, não da pessoa: a mensagem da API é em
      // inglês e não serve para mostrar na tela.
      setStatus("form");
      setLinkError("Não deu pra entrar no sorteio agora. Tente de novo em instantes.");
    }
  }

  if (status === "notfound") {
    return (
      <ErrorScreen
        backTo="/"
        background="var(--coral)"
        code="ERRO · LINK QUEBRADO"
        title="Sorteio não encontrado"
        body="Esse link não leva a nenhum sorteio. Talvez tenha sido copiado pela metade, ou quem organizou apagou o grupo."
        tips
        main={{ label: "Colar outro link", onClick: startOver }}
        alt={{ label: "Voltar ao início", onClick: () => navigate("/") }}
      />
    );
  }

  if (status === "alldone") {
    return (
      <ErrorScreen
        backTo="/"
        background="var(--ambar)"
        code="GRUPO COMPLETO"
        title="Todo mundo já sorteou"
        body={`Todos os nomes de “${groupName}” já foram usados. Se você ficou de fora, peça pra quem organizou criar um novo sorteio.`}
        main={{ label: "Voltar ao início", onClick: () => navigate("/") }}
        alt={{ label: "Colar outro link", onClick: startOver }}
      />
    );
  }

  if (status === "offline") {
    return (
      <ErrorScreen
        backTo="/"
        background="var(--texto-suave)"
        code="SEM INTERNET"
        title="Caiu a conexão"
        body="Não conseguimos falar com o servidor. Confira sua internet e tente de novo — nada do seu sorteio foi perdido."
        main={{
          label: "Tentar de novo",
          onClick: () => {
            setStatus("form");
            void submit();
          },
        }}
        alt={{ label: "Voltar ao início", onClick: () => navigate("/") }}
      />
    );
  }

  const checking = status === "checking";
  const invalid = linkError !== "";

  return (
    <main className="tela com-barra">
      <TopBar title="PARTICIPAR" step="1/3" backTo="/" />

      <h2
        style={{
          margin: 0,
          fontSize: 38,
          lineHeight: 1,
          letterSpacing: "-.04em",
          fontWeight: 700,
        }}
      >
        Cole o <span style={{ color: "var(--lima)" }}>link</span>
        <br />
        do sorteio
      </h2>
      <p style={{ margin: "12px 0 0", fontSize: 15, lineHeight: 1.45, color: "var(--apagado)" }}>
        Quem organizou te mandou um link. Cole aqui pra entrar no grupo.
      </p>

      <form
        onSubmit={(event) => {
          event.preventDefault();
          void submit();
        }}
        style={{
          marginTop: 24,
          border: `2px dashed ${invalid ? "var(--coral)" : "var(--linha-clara)"}`,
          borderRadius: 22,
          padding: 18,
          background: "var(--cartao-fundo)",
          display: "flex",
          flexDirection: "column",
          gap: 12,
        }}
      >
        <label htmlFor="link" className="pf" style={{ fontSize: 11, color: "var(--lima)" }}>
          LINK DO SORTEIO
        </label>

        <div style={{ display: "flex", gap: 8 }}>
          <input
            id="link"
            value={link}
            onChange={(event) => {
              setLink(event.target.value);
              setLinkError("");
            }}
            placeholder={`${linkPrefix()}…`}
            autoComplete="off"
            spellCheck={false}
            aria-invalid={invalid}
            aria-describedby={invalid ? "link-erro" : undefined}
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
            type="button"
            onClick={() => void pasteFromClipboard()}
            style={{
              height: 56,
              padding: "0 14px",
              borderRadius: 14,
              border: "2px solid var(--linha)",
              background: "var(--superficie)",
              color: "var(--texto)",
              display: "flex",
              alignItems: "center",
              gap: 8,
              fontSize: 15,
              fontWeight: 600,
            }}
          >
            <Paste size={16} color="var(--lima)" />
            Colar
          </button>
        </div>

        {invalid && (
          <div
            id="link-erro"
            role="alert"
            style={{
              display: "flex",
              gap: 8,
              alignItems: "flex-start",
              color: "var(--coral-clara)",
              fontSize: 14,
              lineHeight: 1.4,
            }}
          >
            <Alert size={14} style={{ flex: "none", marginTop: 2 }} />
            <span>{linkError}</span>
          </div>
        )}
      </form>

      <div style={{ marginTop: 28, display: "flex", gap: 14, alignItems: "flex-end" }}>
        <Gift mood={invalid ? "sad" : "sus"} size={80} />
        <p
          className="px"
          style={{
            flex: 1,
            margin: "0 0 12px",
            background: "var(--superficie)",
            padding: "12px 14px",
            fontSize: 14,
            lineHeight: 1.4,
            color: "var(--texto-suave)",
          }}
        >
          Dica: o link começa com{" "}
          <b style={{ color: "var(--lima)", fontWeight: 600 }}>{linkPrefix()}</b> e é o mesmo pra
          todo o grupo.
        </p>
      </div>

      <div style={{ marginTop: "auto" }}>
        <button
          type="button"
          onClick={() => void submit()}
          disabled={checking}
          className="px"
          style={{
            height: 64,
            width: "100%",
            border: 0,
            background: "var(--lima)",
            color: "var(--ink)",
            opacity: checking ? 0.6 : 1,
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            padding: "0 22px",
            fontSize: 18,
            fontWeight: 700,
          }}
        >
          {checking ? "Entrando…" : "Entrar no sorteio"}
          <ArrowRight size={20} />
        </button>
      </div>
    </main>
  );
}
