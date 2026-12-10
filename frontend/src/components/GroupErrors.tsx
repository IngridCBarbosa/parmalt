// As três telas de erro do sorteio, com o texto do protótipo.
//
// Moram juntas porque mais de uma tela cai nelas: a de colar o link e a de
// escolher o nome, e depois a de rever o resultado. Quem mostra o erro só
// decide para onde vão os dois botões.

import { ErrorScreen } from "./ErrorScreen";

interface Actions {
  /** Volta para a tela de colar o link, com o campo limpo. */
  onPasteAnother: () => void;
  onHome: () => void;
  /** Para onde a barra do topo volta. */
  backTo: string;
}

/** Link que não leva a sorteio nenhum: 404 da API, ou link pela metade. */
export function GroupNotFoundScreen({ onPasteAnother, onHome, backTo }: Actions) {
  return (
    <ErrorScreen
      backTo={backTo}
      background="var(--coral)"
      code="ERRO · LINK QUEBRADO"
      title="Sorteio não encontrado"
      body="Esse link não leva a nenhum sorteio. Talvez tenha sido copiado pela metade, ou quem organizou apagou o grupo."
      tips
      main={{ label: "Colar outro link", onClick: onPasteAnother }}
      alt={{ label: "Voltar ao início", onClick: onHome }}
    />
  );
}

/** Grupo em que todos os nomes já foram tirados: não há o que sortear. */
export function AllDoneScreen({
  groupName,
  onPasteAnother,
  onHome,
  backTo,
}: Actions & { groupName: string }) {
  return (
    <ErrorScreen
      backTo={backTo}
      background="var(--ambar)"
      code="GRUPO COMPLETO"
      title="Todo mundo já sorteou"
      body={`Todos os nomes de “${groupName}” já foram usados. Se você ficou de fora, peça pra quem organizou criar um novo sorteio.`}
      main={{ label: "Voltar ao início", onClick: onHome }}
      alt={{ label: "Colar outro link", onClick: onPasteAnother }}
    />
  );
}

/** A API não respondeu: sem internet, fora do ar, ou CORS no caminho. */
export function OfflineScreen({
  onRetry,
  onHome,
  backTo,
}: Pick<Actions, "onHome" | "backTo"> & { onRetry: () => void }) {
  return (
    <ErrorScreen
      backTo={backTo}
      background="var(--texto-suave)"
      code="SEM INTERNET"
      title="Caiu a conexão"
      body="Não conseguimos falar com o servidor. Confira sua internet e tente de novo — nada do seu sorteio foi perdido."
      main={{ label: "Tentar de novo", onClick: onRetry }}
      alt={{ label: "Voltar ao início", onClick: onHome }}
    />
  );
}

/**
 * Falha nossa: a API respondeu, mas com erro. Não existe no protótipo, e
 * precisa existir — a mensagem da API é em inglês e não serve para a tela,
 * e dizer "confira sua internet" para um 500 seria mentira.
 */
export function ServerErrorScreen({
  onRetry,
  onHome,
  backTo,
}: Pick<Actions, "onHome" | "backTo"> & { onRetry: () => void }) {
  return (
    <ErrorScreen
      backTo={backTo}
      background="var(--coral)"
      code="ERRO · DO NOSSO LADO"
      title="Deu problema aqui"
      body="O servidor respondeu com erro. Não é você: tente de novo em instantes."
      main={{ label: "Tentar de novo", onClick: onRetry }}
      alt={{ label: "Voltar ao início", onClick: onHome }}
    />
  );
}
