// O estado do aviso que sobe por cima da tela.
//
// Fica fora de components/ porque é estado, não desenho: o Toast só mostra o
// que este hook guarda. Separados, o fast refresh do Vite continua trocando a
// tela sem recarregar a página.

import { useCallback, useEffect, useRef, useState } from "react";

export interface ToastMessage {
  text: string;
  kind: "ok" | "err";
}

/** Quanto tempo o aviso fica na tela, como no protótipo. */
const lifetimeMs = 2_800;

/**
 * Guarda o aviso da vez e o apaga sozinho. Chamar showToast de novo troca o
 * texto e reinicia a contagem — dois toques seguidos não empilham avisos.
 */
export function useToast() {
  const [toast, setToast] = useState<ToastMessage | null>(null);
  const timer = useRef<number | undefined>(undefined);

  // Sair da tela com a contagem em pé deixaria um setState em componente
  // desmontado.
  useEffect(() => () => window.clearTimeout(timer.current), []);

  const showToast = useCallback((text: string, kind: ToastMessage["kind"]) => {
    setToast({ text, kind });
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => setToast(null), lifetimeMs);
  }, []);

  const hideToast = useCallback(() => {
    window.clearTimeout(timer.current);
    setToast(null);
  }, []);

  return { toast, showToast, hideToast };
}
