// A espera do "Gerar link": a caixa sendo embrulhada enquanto a API cria o
// grupo.
//
// Mesma honestidade da tela do sorteio: a barra não enche antes da resposta
// chegar. Criar um grupo é uma transação com todos os participantes, e o
// servidor do plano grátis dorme — pode levar segundos.

import { useEffect, useState } from "react";

import { Gift } from "./Gift";

/** Quantos quadradinhos a barra tem, como no protótipo. */
const blocks = 12;

/** Até onde a barra vai sozinha. O resto é a resposta da API. */
const ceiling = 0.92;

export function Wrapping() {
  const [tick, setTick] = useState(0);

  useEffect(() => {
    const handle = window.setInterval(() => {
      setTick((current) => current + 1);
    }, 110);

    return () => window.clearInterval(handle);
  }, []);

  const progress = Math.min(tick / blocks, ceiling);
  const filled = Math.round(progress * blocks);

  return (
    <main
      className="tela"
      style={{ alignItems: "center", justifyContent: "center", gap: 28 }}
    >
      <div className="shake">
        <Gift mood="happy" size={150} />
      </div>

      <p className="pf" style={{ margin: 0, fontSize: 14, color: "var(--lima)" }}>
        EMBRULHANDO O SORTEIO
        <span className="blink">_</span>
      </p>

      <div
        role="progressbar"
        aria-label="Gerando link"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={Math.round(progress * 100)}
        style={{ display: "flex", gap: 6 }}
      >
        {Array.from({ length: blocks }, (_, index) => (
          <div
            key={index}
            style={{
              width: 20,
              height: 20,
              background: index < filled ? "var(--lima)" : "#23261e",
            }}
          />
        ))}
      </div>
    </main>
  );
}
