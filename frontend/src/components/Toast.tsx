// O aviso que sobe por cima da tela e sai sozinho.
//
// É aviso, não erro de formulário: serve para o que a pessoa fez e não deu
// (tocar num nome já sorteado) ou para o que deu certo (link copiado). Erro
// que exige conserto fica no campo, junto do campo.
//
// Quem guarda o texto e o tempo é useToast, em lib/.

import type { ToastMessage } from "../lib/useToast";

import { Alert, Check } from "./icons";

interface ToastProps {
  message: ToastMessage;
  /** Distância do rodapé, para não cobrir o botão da tela. */
  bottom?: number;
}

export function Toast({ message, bottom = 112 }: ToastProps) {
  const failed = message.kind === "err";

  return (
    <div
      role="status"
      className="rise"
      style={{
        position: "fixed",
        left: 16,
        right: 16,
        bottom,
        maxWidth: 398,
        margin: "0 auto",
        zIndex: 25,
        display: "flex",
        gap: 10,
        alignItems: "center",
        padding: "14px 16px",
        borderRadius: 16,
        background: failed ? "var(--coral-clara)" : "var(--lima)",
        color: "var(--ink)",
        fontSize: 15,
        fontWeight: 600,
        lineHeight: 1.35,
      }}
    >
      {failed ? (
        <Alert size={16} style={{ flex: "none" }} />
      ) : (
        <Check size={16} style={{ flex: "none" }} />
      )}
      <span>{message.text}</span>
    </div>
  );
}
