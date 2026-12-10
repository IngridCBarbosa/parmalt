// A rota que envolve as duas telas de criar o sorteio.
//
// Não desenha nada: só segura o rascunho enquanto a pessoa vai e volta entre
// "dados do grupo" e "quem vai participar". Sem isto, voltar um passo para
// trocar a data apagaria a lista de nomes inteira.

import { useCallback, useState } from "react";
import { Outlet } from "react-router-dom";

import type { NewGroupContext, NewGroupDraft } from "../lib/newGroup";
import { emptyDraft } from "../lib/newGroup";

export function NewGroup() {
  const [draft, setDraft] = useState<NewGroupDraft>(emptyDraft);

  const patch = useCallback((changes: Partial<NewGroupDraft>) => {
    setDraft((current) => ({ ...current, ...changes }));
  }, []);

  const context: NewGroupContext = { draft, patch };

  return <Outlet context={context} />;
}
