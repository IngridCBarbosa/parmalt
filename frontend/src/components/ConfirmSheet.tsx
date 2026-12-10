// A folha que sobe do rodapé para confirmar o nome antes de sortear.
//
// Existe porque o sorteio não tem volta: o nome escolhido fica bloqueado para
// sempre, inclusive para a própria pessoa em outro celular. Um toque errado
// na grade de nomes tira o sorteio de outra pessoa.

import { useEffect, useRef } from "react";

import { Gift } from "./Gift";

interface ConfirmSheetProps {
  /** O nome em que a pessoa tocou. */
  name: string;
  onConfirm: () => void;
  onCancel: () => void;
  /** Enquanto o sorteio está sendo pedido, os botões não respondem. */
  busy?: boolean;
}

export function ConfirmSheet({ name, onConfirm, onCancel, busy = false }: ConfirmSheetProps) {
  const confirmButton = useRef<HTMLButtonElement>(null);

  // Abrir a folha leva o foco para dentro dela, e Esc fecha: quem usa teclado
  // ou leitor de tela não fica preso na grade de nomes atrás.
  useEffect(() => {
    confirmButton.current?.focus();

    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        onCancel();
      }
    }

    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [onCancel]);

  return (
    <div
      onClick={(event) => {
        if (event.target === event.currentTarget) {
          onCancel();
        }
      }}
      style={{
        position: "fixed",
        inset: 0,
        background: "rgba(5,6,4,.74)",
        zIndex: 20,
        display: "flex",
        alignItems: "flex-end",
        justifyContent: "center",
      }}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="confirma-titulo"
        className="rise"
        style={{
          width: "100%",
          maxWidth: 430,
          background: "var(--cartao)",
          borderTop: "2px solid var(--linha)",
          borderRadius: "28px 28px 0 0",
          padding: "14px 24px 32px",
          boxSizing: "border-box",
          display: "flex",
          flexDirection: "column",
          gap: 14,
        }}
      >
        <div
          style={{
            width: 44,
            height: 5,
            borderRadius: 3,
            background: "var(--linha-clara)",
            alignSelf: "center",
          }}
        />

        <div style={{ display: "flex", gap: 16, alignItems: "center" }}>
          <Gift mood="sus" size={68} />
          <div style={{ minWidth: 0 }}>
            <p className="pf" style={{ margin: 0, fontSize: 11, color: "var(--lima)" }}>
              CONFIRMA?
            </p>
            <h3
              id="confirma-titulo"
              style={{
                margin: "4px 0 0",
                fontSize: 28,
                lineHeight: 1.05,
                letterSpacing: "-.03em",
                fontWeight: 700,
              }}
            >
              Você é {name}?
            </h3>
          </div>
        </div>

        <p style={{ margin: 0, fontSize: 15, lineHeight: 1.45, color: "var(--apagado)" }}>
          Depois do sorteio esse nome fica bloqueado. Ninguém mais consegue usá-lo — nem você em
          outro celular.
        </p>

        <button
          ref={confirmButton}
          type="button"
          onClick={onConfirm}
          disabled={busy}
          className="px"
          style={{
            height: 64,
            width: "100%",
            border: 0,
            background: "var(--lima)",
            color: "var(--ink)",
            opacity: busy ? 0.6 : 1,
            fontSize: 18,
            fontWeight: 700,
          }}
        >
          {busy ? "Sorteando…" : "Sim, sou eu — sortear"}
        </button>
        <button
          type="button"
          onClick={onCancel}
          disabled={busy}
          style={{
            height: 56,
            width: "100%",
            borderRadius: 18,
            border: "2px solid var(--linha-clara)",
            background: "transparent",
            color: "var(--texto)",
            fontSize: 16,
            fontWeight: 600,
          }}
        >
          Não, escolher outro
        </button>
      </div>
    </div>
  );
}
