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
 *
 * initialError é o aviso que já nasce na tela: serve para a tela que chega
 * com um recado de outra, como "esse nome já sorteou". Nasce no useState, e
 * não num efeito, para a tela não renderizar duas vezes só por causa dele.
 */
export function useToast(initialError?: string) {
  const [toast, setToast] = useState<ToastMessage | null>(
    initialError === undefined ? null : { text: initialError, kind: "err" },
  );
  const timer = useRef<number | undefined>(undefined);

  // Arma a contagem do aviso que já nasceu na tela, e desarma o que estiver
  // pendente ao sair: sem isto sobraria um setState em componente desmontado.
  useEffect(() => {
    if (initialError !== undefined) {
      timer.current = window.setTimeout(() => setToast(null), lifetimeMs);
    }
    return () => window.clearTimeout(timer.current);
  }, [initialError]);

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
