// A tela de erro do protótipo: um painel colorido grande com o presente
// triste, o que aconteceu em letras miúdas, e duas saídas.
//
// É um componente, e não três telas, porque as três do protótipo
// (err-notfound, err-alldone, err-offline) só mudam de cor e de texto. O que
// muda de verdade são as saídas, e elas vêm de quem mostra o erro.

import type { ReactNode } from "react";

import { linkPrefix } from "../lib/linkToken";
import { Gift } from "./Gift";
import { TopBar } from "./TopBar";

export interface ErrorAction {
  label: string;
  onClick: () => void;
}

interface ErrorScreenProps {
  /** A cor do painel: coral para link quebrado, âmbar para grupo completo. */
  background: string;
  /** O que aconteceu, em letra de pixel. Ex.: "ERRO · LINK QUEBRADO". */
  code: string;
  title: string;
  body: ReactNode;
  /** As dicas de link, só onde elas ajudam. */
  tips?: boolean;
  main: ErrorAction;
  alt: ErrorAction;
  /** Para onde a barra do topo volta. */
  backTo: string;
}

export function ErrorScreen({
  background,
  code,
  title,
  body,
  tips = false,
  main,
  alt,
  backTo,
}: ErrorScreenProps) {
  return (
    <main className="tela com-barra" style={{ paddingTop: 84 }}>
      <TopBar title="OPS!" backTo={backTo} />

      <div
        style={{
          position: "relative",
          overflow: "hidden",
          borderRadius: 28,
          backgroundColor: background,
          backgroundImage:
            "linear-gradient(rgba(13,14,11,.07) 1px, transparent 1px)," +
            "linear-gradient(90deg, rgba(13,14,11,.07) 1px, transparent 1px)",
          backgroundSize: "24px 24px",
          color: "var(--ink)",
          padding: 22,
          height: 300,
          boxSizing: "border-box",
          flex: "none",
        }}
      >
        <p className="pf" style={{ margin: 0, fontSize: 11 }}>
          {code}
        </p>
        <h2
          style={{
            margin: "10px 0 0",
            fontSize: 40,
            lineHeight: 0.98,
            letterSpacing: "-.04em",
            fontWeight: 700,
            maxWidth: 230,
          }}
        >
          {title}
        </h2>
        <div style={{ position: "absolute", right: 18, bottom: 14 }}>
          <Gift mood="sad" size={120} />
        </div>
      </div>

      <p style={{ margin: "20px 0 0", fontSize: 16, lineHeight: 1.5, color: "var(--texto-suave)" }}>
        {body}
      </p>

      {tips && (
        <div
          style={{
            marginTop: 14,
            display: "flex",
            flexDirection: "column",
            gap: 8,
            fontSize: 14,
            color: "var(--apagado)",
          }}
        >
          {[
            `O link começa com ${linkPrefix()}`,
            "Não tem espaço nem pedaço faltando",
            "Ainda não foi? Peça o link de novo",
          ].map((tip) => (
            <div key={tip} style={{ display: "flex", gap: 10, alignItems: "center" }}>
              <span style={{ width: 6, height: 6, background: "var(--lima)", flex: "none" }} />
              {tip}
            </div>
          ))}
        </div>
      )}

      <div style={{ marginTop: "auto", display: "flex", flexDirection: "column", gap: 10 }}>
        <button
          type="button"
          onClick={main.onClick}
          className="px"
          style={{
            height: 64,
            width: "100%",
            border: 0,
            background: "var(--lima)",
            color: "var(--ink)",
            fontSize: 18,
            fontWeight: 700,
          }}
        >
          {main.label}
        </button>
        <button
          type="button"
          onClick={alt.onClick}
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
          {alt.label}
        </button>
      </div>
    </main>
  );
}
