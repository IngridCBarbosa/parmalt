// A barra do topo das telas internas: voltar, o que é esta tela, e em que
// passo do caminho ela está.
//
// Fica fixa no topo da tela (position: absolute dentro de .tela), por isso as
// telas que a usam levam a classe "com-barra", que abre espaço para ela.

import { Link } from "react-router-dom";

import { ArrowLeft } from "./icons";

interface TopBarProps {
  /** O título em letra de pixel, em maiúsculas. Ex.: "PARTICIPAR". */
  title: string;
  /** O passo, à direita. Ex.: "1/3". Vazio esconde. */
  step?: string;
  /** Para onde o botão de voltar leva. */
  backTo: string;
}

export function TopBar({ title, step = "", backTo }: TopBarProps) {
  return (
    <div
      style={{
        position: "absolute",
        left: 0,
        right: 0,
        top: 0,
        height: 72,
        display: "flex",
        alignItems: "center",
        justifyContent: "space-between",
        padding: "0 16px",
        boxSizing: "border-box",
        zIndex: 5,
      }}
    >
      <Link
        to={backTo}
        aria-label="Voltar"
        style={{
          width: 44,
          height: 44,
          borderRadius: 14,
          border: "2px solid var(--linha)",
          background: "var(--cartao)",
          color: "var(--texto)",
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
        }}
      >
        <ArrowLeft size={16} />
      </Link>

      <span className="pf" style={{ fontSize: 12, color: "var(--apagado)" }}>
        {title}
      </span>

      <span
        className="pf"
        style={{ minWidth: 44, textAlign: "right", fontSize: 12, color: "var(--lima)" }}
      >
        {step}
      </span>
    </div>
  );
}
