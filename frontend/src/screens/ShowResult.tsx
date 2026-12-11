// Tela do resultado: o nome que a pessoa tirou.
//
// Vem de dois lugares. Quando chega do sorteio, o grupo vem pronto no state
// da navegação e nada é buscado — o nome aparece na hora. Quando a pessoa
// volta depois (recarregou, ou abriu o endereço de novo), o resultado é
// reconferido na API com o result_token guardado neste navegador: é a única
// senha que existe, e é ela que faz o resultado continuar de pé.
//
// Sem resultado guardado aqui não há o que mostrar, e a tela devolve a pessoa
// para a lista de nomes. É o "fica guardado só neste celular" funcionando.

import { useCallback, useEffect, useRef, useState } from "react";
import { Navigate, useLocation, useNavigate, useParams } from "react-router-dom";

import { ApiError, NetworkError } from "../api/client";
import { getGroup, getResult } from "../api/group";
import { Gift } from "../components/Gift";
import { GroupNotFoundScreen, OfflineScreen, ServerErrorScreen } from "../components/GroupErrors";
import { Toast } from "../components/Toast";
import { TopBar } from "../components/TopBar";
import { Camera } from "../components/icons";
import { formatDay, formatValue } from "../lib/format";
import { drawResultImage } from "../lib/resultImage";
import { forgetResult, readResult } from "../lib/resultStore";
import { saveImage } from "../lib/saveImage";
import { useToast } from "../lib/useToast";
import type { Group } from "../types/group";

/** O que a tela do sorteio manda junto, para esta não precisar buscar nada. */
interface ResultState {
  group: Group | null;
  savedOnDevice?: boolean;
  /** Qual dos resultados guardados aqui é para mostrar. */
  participantId?: string;
}

type Problem = "notfound" | "offline" | "failed" | "gone";

/** O confete do protótipo: posição, tamanho, cor e atraso de cada pedaço. */
const confetti = [
  { left: "8%", size: 10, color: "var(--lima)", delay: "-.2s" },
  { left: "18%", size: 8, color: "var(--coral-clara)", delay: "-1.4s" },
  { left: "29%", size: 12, color: "var(--texto)", delay: "-2.3s" },
  { left: "41%", size: 8, color: "var(--azul)", delay: "-.8s" },
  { left: "52%", size: 10, color: "var(--lima)", delay: "-2.9s" },
  { left: "63%", size: 8, color: "var(--ambar)", delay: "-1.9s" },
  { left: "74%", size: 12, color: "var(--lima)", delay: "-.5s" },
  { left: "84%", size: 8, color: "var(--texto)", delay: "-2.6s" },
  { left: "92%", size: 10, color: "var(--coral-clara)", delay: "-1.1s" },
  { left: "35%", size: 6, color: "var(--lima)", delay: "-3s" },
];

export function ShowResult() {
  const { token = "" } = useParams();
  const navigate = useNavigate();
  const location = useLocation();
  const fresh = location.state as ResultState | null;

  // Lido uma vez: o localStorage não muda enquanto a tela está aberta.
  //
  // Quem veio do sorteio, ou de tocar no próprio nome na lista, diz de qual
  // pessoa é o resultado. Quem abriu o endereço na mão vê o último sorteio
  // feito neste celular — num celular passado de mão em mão, é o de quem
  // acabou de sortear.
  const [stored] = useState(() => readResult(token, fresh?.participantId));

  const [group, setGroup] = useState<Group | null>(fresh?.group ?? null);
  const [friendName, setFriendName] = useState(stored?.friendName ?? "");
  const [problem, setProblem] = useState<Problem | null>(null);
  const [attempt, setAttempt] = useState(0);
  const [image, setImage] = useState<Blob | null>(null);
  const [saving, setSaving] = useState(false);
  const [flashing, setFlashing] = useState(false);
  const { toast, showToast } = useToast();

  // O presente desenhado na tela: a imagem do resultado reaproveita este
  // mesmo SVG, para não ter o traço dele copiado em dois lugares.
  const giftBox = useRef<HTMLDivElement>(null);

  const resultToken = stored?.resultToken ?? "";

  /** O que vai na imagem, igual ao que esta tela mostra. */
  const imageData = useCallback(
    () => ({
      participantName: stored?.participantName ?? "",
      friendName,
      groupName: group?.name ?? "",
      value: formatValue(group?.suggestedValueCents ?? null),
      exchangeDay: formatDay(group?.exchangeDate ?? null),
      giftSvg: giftBox.current?.querySelector("svg") ?? null,
    }),
    [stored, friendName, group],
  );

  // Decidido uma vez, na primeira renderização: ou o grupo veio pronto do
  // sorteio, ou esta tela busca. Se dependesse do estado que ela mesma
  // escreve, o efeito reiniciaria no meio e jogaria fora a resposta que
  // estava vindo.
  const [needsLoad] = useState(() => (fresh?.group ?? null) === null);

  useEffect(() => {
    if (!needsLoad || resultToken === "") {
      return;
    }

    let current = true;
    let groupLoaded = false;

    // Em sequência, e não em paralelo, para saber qual dos dois falhou: 404
    // no grupo é sorteio que não existe mais; 404 no resultado é token que a
    // API não reconhece.
    (async () => {
      const loadedGroup = await getGroup(token);
      if (!current) {
        return;
      }
      groupLoaded = true;
      setGroup(loadedGroup);

      const result = await getResult(token, resultToken);
      if (current) {
        setFriendName(result.friend.name);
      }
    })().catch((error: unknown) => {
      if (!current) {
        return;
      }

      if (error instanceof ApiError && error.status === 404) {
        setProblem(groupLoaded ? "gone" : "notfound");
        return;
      }
      if (error instanceof NetworkError) {
        setProblem("offline");
        return;
      }
      setProblem("failed");
    });

    return () => {
      current = false;
    };
  }, [needsLoad, token, resultToken, attempt]);

  // Desenha a imagem assim que o resultado está na tela, antes de alguém
  // pedir. É isso que deixa o toque em "Salvar print" chamar a folha de
  // compartilhar na mesma hora, sem espera no meio.
  useEffect(() => {
    if (group === null || friendName === "" || image !== null) {
      return;
    }

    let current = true;

    drawResultImage(imageData())
      .then((blob) => {
        if (current) {
          setImage(blob);
        }
      })
      .catch(() => {
        // Sem imagem pronta, o botão tenta de novo no toque.
      });

    return () => {
      current = false;
    };
  }, [group, friendName, image, imageData]);

  // Entrega a imagem já pronta ao celular. Isto corre inteiro no toque,
  // sem await antes: o Safari do iPhone recusa a folha de compartilhar
  // quando ela é chamada depois de uma espera, por não considerar mais o
  // toque como gesto da pessoa.
  function share(ready: Blob) {
    setFlashing(true);
    window.setTimeout(() => setFlashing(false), 450);

    saveImage(ready, "amigo-secreto.png")
      .then((outcome) => {
        // No caminho da folha o próprio sistema já dá o retorno; só o
        // download precisa de aviso, porque o arquivo cai sem nada na tela.
        if (outcome === "downloaded") {
          showToast("Imagem salva nos seus downloads.", "ok");
        }
      })
      .catch(() => {
        showToast("Não deu pra salvar a imagem. Tire um print da tela.", "err");
      });
  }

  /**
   * O "Salvar print" do protótipo. Não é print de tela — nenhum navegador
   * sabe fazer isso, e nem deveria — é uma imagem que o app desenha com o
   * que esta tela mostra. No celular a folha do sistema oferece "Salvar
   * imagem"; onde ela não existe, vira download.
   */
  function savePrint() {
    if (saving) {
      return;
    }

    if (image !== null) {
      share(image);
      return;
    }

    // Caminho raro: a pessoa tocou antes de a imagem ficar pronta.
    setSaving(true);
    drawResultImage(imageData())
      .then((blob) => {
        setImage(blob);
        share(blob);
      })
      .catch(() => {
        showToast("Não deu pra gerar a imagem. Tire um print da tela.", "err");
      })
      .finally(() => setSaving(false));
  }

  if (stored === null) {
    return <Navigate to={`/s/${token}`} replace />;
  }

  // Token que a API não reconhece: o grupo foi refeito, ou o que está
  // guardado aqui é de outro sorteio. Esquecer e voltar para a lista é o
  // único caminho honesto — não há resultado para mostrar.
  if (problem === "gone") {
    forgetResult(token, stored.participantId);
    return (
      <Navigate to={`/s/${token}`} replace state={{ staleFor: stored.participantName }} />
    );
  }

  const goHome = () => navigate("/");
  const retry = () => {
    setProblem(null);
    setAttempt((n) => n + 1);
  };

  if (problem === "notfound") {
    return (
      <GroupNotFoundScreen
        backTo="/"
        onPasteAnother={() => navigate("/entrar")}
        onHome={goHome}
      />
    );
  }
  if (problem === "offline") {
    return <OfflineScreen backTo="/" onRetry={retry} onHome={goHome} />;
  }
  if (problem === "failed") {
    return <ServerErrorScreen backTo="/" onRetry={retry} onHome={goHome} />;
  }

  if (group === null) {
    return (
      <main className="tela com-barra" style={{ paddingTop: 84 }}>
        <TopBar title="RESULTADO" step="3/3" backTo="/" />
        <div
          style={{
            flex: 1,
            display: "flex",
            flexDirection: "column",
            alignItems: "center",
            justifyContent: "center",
            gap: 24,
          }}
        >
          <Gift mood="joy" size={120} open className="bob" />
          <p className="pf" style={{ margin: 0, fontSize: 13, color: "var(--lima)" }}>
            ABRINDO O RESULTADO
            <span className="blink">_</span>
          </p>
        </div>
      </main>
    );
  }

  const savedOnDevice = fresh?.savedOnDevice ?? true;

  return (
    <main className="tela com-barra" style={{ paddingTop: 84 }}>
      <TopBar title="RESULTADO" step="3/3" backTo="/" />

      <div
        aria-hidden="true"
        style={{ position: "absolute", inset: 0, overflow: "hidden", pointerEvents: "none" }}
      >
        {confetti.map((piece) => (
          <div
            key={piece.left + piece.delay}
            className="fall"
            style={{
              left: piece.left,
              width: piece.size,
              height: piece.size,
              background: piece.color,
              animationDelay: piece.delay,
            }}
          />
        ))}
      </div>

      <p className="pf" style={{ margin: 0, fontSize: 12, color: "var(--lima)", position: "relative" }}>
        {stored.participantName.toUpperCase()}, VOCÊ TIROU
      </p>

      <h2
        style={{
          margin: "8px 0 0",
          fontSize: friendName.length > 9 ? 50 : 68,
          lineHeight: 0.95,
          letterSpacing: "-.05em",
          fontWeight: 700,
          color: "var(--lima)",
          overflowWrap: "anywhere",
          position: "relative",
        }}
      >
        {friendName}
      </h2>

      <div
        ref={giftBox}
        style={{ display: "flex", justifyContent: "center", marginTop: 10, position: "relative" }}
      >
        <Gift mood="joy" open size={164} />
      </div>

      <div
        style={{
          marginTop: 14,
          background: "var(--cartao)",
          border: "2px solid var(--linha)",
          borderRadius: 20,
          padding: "14px 16px",
          display: "flex",
          flexDirection: "column",
          gap: 10,
          position: "relative",
          flex: "none",
        }}
      >
        <div>
          <div className="pf" style={{ fontSize: 10, color: "var(--apagado)" }}>
            GRUPO
          </div>
          <div style={{ fontSize: 16, fontWeight: 600, marginTop: 3 }}>{group.name}</div>
        </div>

        <div style={{ display: "grid", gridTemplateColumns: "repeat(2, minmax(0, 1fr))", gap: 10 }}>
          {[
            ["VALOR", formatValue(group.suggestedValueCents)],
            ["TROCA", formatDay(group.exchangeDate)],
          ].map(([label, value]) => (
            <div key={label}>
              <div className="pf" style={{ fontSize: 10, color: "var(--apagado)" }}>
                {label}
              </div>
              <div style={{ fontSize: 16, fontWeight: 600, marginTop: 3 }}>{value}</div>
            </div>
          ))}
        </div>
      </div>

      <p
        className="pf"
        style={{
          margin: "14px 0 0",
          fontSize: 11,
          textAlign: "center",
          color: "var(--texto)",
          position: "relative",
        }}
      >
        PSIU! É SEGREDO.
      </p>

      <div
        style={{
          marginTop: "auto",
          display: "flex",
          flexDirection: "column",
          gap: 10,
          position: "relative",
        }}
      >
        <p
          style={{
            margin: "0 0 4px",
            fontSize: 13,
            lineHeight: 1.4,
            color: savedOnDevice ? "var(--apagado)" : "var(--coral-clara)",
            textAlign: "center",
          }}
        >
          {savedOnDevice ? (
            <>
              O resultado fica guardado só neste celular.
              <br />
              Salve a imagem pra não depender dele.
            </>
          ) : (
            <>
              Não deu pra guardar neste navegador.
              <br />
              Salve a imagem agora pra não perder.
            </>
          )}
        </p>

        <button
          type="button"
          onClick={() => void savePrint()}
          disabled={saving}
          className="px"
          style={{
            height: 64,
            width: "100%",
            border: 0,
            background: "var(--lima)",
            color: "var(--ink)",
            opacity: saving ? 0.6 : 1,
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            padding: "0 22px",
            fontSize: 18,
            fontWeight: 700,
          }}
        >
          {saving ? "Gerando a imagem…" : "Salvar print"}
          <Camera size={20} />
        </button>

        <button
          type="button"
          onClick={goHome}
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
          Voltar ao início
        </button>
      </div>

      {toast !== null && <Toast message={toast} bottom={230} />}

      {/* O clarão do protótipo, agora com o que ele prometia atrás: a
          imagem é gerada de verdade neste instante. */}
      {flashing && (
        <div
          className="flash"
          aria-hidden="true"
          style={{
            position: "fixed",
            inset: 0,
            background: "#ffffff",
            zIndex: 30,
            pointerEvents: "none",
          }}
        />
      )}
    </main>
  );
}
