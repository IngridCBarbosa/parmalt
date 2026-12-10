// O mascote: um presentinho em pixel art, desenhado com retângulos.
//
// Ele carrega o humor da tela — é o que dá voz ao app sem precisar de texto.
// Veio do protótipo; os números do SVG são os mesmos, retângulo a retângulo.

export type GiftMood = "happy" | "joy" | "sus" | "wow" | "sad";

interface GiftProps {
  /** Expressão do rosto. */
  mood?: GiftMood;
  /** Tampa levantada, mostrando o que tem dentro. */
  open?: boolean;
  /** Largura em pixels. A altura sai daí, na proporção 1,25. */
  size?: number;
  /** Classe de animação da casca (bob, shake...). */
  className?: string;
}

const nomes: Record<GiftMood, string> = {
  happy: "feliz",
  joy: "contente",
  sus: "desconfiado",
  wow: "surpreso",
  sad: "triste",
};

/** Converte booleano no atributo display do SVG. */
function mostra(visivel: boolean): "inline" | "none" {
  return visivel ? "inline" : "none";
}

export function Gift({ mood = "happy", open = false, size = 200, className }: GiftProps) {
  const dentro = mostra(open);
  const bochechas = mostra(mood !== "sad" && mood !== "sus");

  return (
    <div className={className} style={{ width: size, height: Math.round(size * 1.25) }}>
      <svg
        viewBox="0 -5 20 25"
        width="100%"
        height="100%"
        shapeRendering="crispEdges"
        role="img"
        aria-label={`Mascote presente ${nomes[mood]}${open ? ", aberto" : ""}`}
        style={{ display: "block", overflow: "visible" }}
      >
        {/* Caixa */}
        <rect x="1" y="7" width="18" height="13" fill="#0D0E0B" />
        <rect x="2" y="8" width="16" height="11" fill="#C8F53A" />
        <rect x="16" y="8" width="2" height="11" fill="#A9D624" />
        <rect x="2" y="18" width="16" height="1" fill="#94BE17" />
        <rect x="9" y="8" width="2" height="11" fill="#F1F5E6" />
        <rect x="10" y="8" width="1" height="11" fill="#D4DAC3" />

        {/* O que aparece quando a tampa sobe */}
        <rect x="2" y="8" width="16" height="1" fill="#0D0E0B" display={dentro} />
        <rect x="4" y="5" width="1" height="2" fill="#E6FF94" display={dentro} />
        <rect x="15" y="5" width="1" height="2" fill="#E6FF94" display={dentro} />
        <rect x="7" y="6" width="1" height="1" fill="#F1F5E6" display={dentro} />
        <rect x="12" y="5" width="1" height="1" fill="#F1F5E6" display={dentro} />

        {/* Tampa e laço */}
        <g transform={open ? "translate(-1 -5)" : "translate(0 0)"}>
          <rect x="0" y="4" width="20" height="5" fill="#0D0E0B" />
          <rect x="1" y="5" width="18" height="3" fill="#C8F53A" />
          <rect x="1" y="7" width="18" height="1" fill="#94BE17" />
          <rect x="2" y="5" width="3" height="1" fill="#E6FF94" />
          <rect x="9" y="5" width="2" height="3" fill="#F1F5E6" />
          <rect x="10" y="5" width="1" height="3" fill="#D4DAC3" />
          <rect x="4" y="1" width="3" height="1" fill="#F1F5E6" />
          <rect x="3" y="2" width="6" height="2" fill="#F1F5E6" />
          <rect x="4" y="4" width="5" height="1" fill="#F1F5E6" />
          <rect x="5" y="2" width="2" height="1" fill="#A3AA95" />
          <rect x="13" y="1" width="3" height="1" fill="#F1F5E6" />
          <rect x="11" y="2" width="6" height="2" fill="#F1F5E6" />
          <rect x="11" y="4" width="5" height="1" fill="#F1F5E6" />
          <rect x="13" y="2" width="2" height="1" fill="#A3AA95" />
          <rect x="9" y="3" width="2" height="2" fill="#D4DAC3" />
        </g>

        {/* Olhos, um grupo por humor */}
        <g display={mostra(mood === "happy")} fill="#0D0E0B">
          <rect x="5" y="11" width="2" height="2" />
          <rect x="13" y="11" width="2" height="2" />
          <rect x="5" y="11" width="1" height="1" fill="#FFFFFF" />
          <rect x="13" y="11" width="1" height="1" fill="#FFFFFF" />
        </g>
        <g display={mostra(mood === "joy")} fill="#0D0E0B">
          <rect x="4" y="12" width="1" height="1" />
          <rect x="5" y="11" width="2" height="1" />
          <rect x="7" y="12" width="1" height="1" />
          <rect x="12" y="12" width="1" height="1" />
          <rect x="13" y="11" width="2" height="1" />
          <rect x="15" y="12" width="1" height="1" />
        </g>
        <g display={mostra(mood === "sus")} fill="#0D0E0B">
          <rect x="4" y="11" width="4" height="1" />
          <rect x="6" y="12" width="2" height="1" />
          <rect x="12" y="11" width="4" height="1" />
          <rect x="14" y="12" width="2" height="1" />
        </g>
        <g display={mostra(mood === "wow")} fill="#0D0E0B">
          <rect x="4" y="10" width="3" height="3" />
          <rect x="13" y="10" width="3" height="3" />
          <rect x="4" y="10" width="1" height="1" fill="#FFFFFF" />
          <rect x="13" y="10" width="1" height="1" fill="#FFFFFF" />
        </g>
        <g display={mostra(mood === "sad")} fill="#0D0E0B">
          <rect x="4" y="12" width="3" height="1" />
          <rect x="13" y="12" width="3" height="1" />
          <rect x="4" y="10" width="1" height="1" />
          <rect x="15" y="10" width="1" height="1" />
          <rect x="5" y="13" width="1" height="2" fill="#7CCBFF" />
        </g>

        {/* Bochechas */}
        <g display={bochechas} fill="#FF8C78">
          <rect x="3" y="14" width="2" height="1" />
          <rect x="15" y="14" width="2" height="1" />
        </g>

        {/* Boca */}
        <g display={mostra(mood === "happy" || mood === "joy")} fill="#0D0E0B">
          <rect x="8" y="14" width="1" height="1" />
          <rect x="11" y="14" width="1" height="1" />
          <rect x="9" y="15" width="2" height="1" />
        </g>
        <g display={mostra(mood === "sad")} fill="#0D0E0B">
          <rect x="9" y="14" width="2" height="1" />
          <rect x="8" y="15" width="1" height="1" />
          <rect x="11" y="15" width="1" height="1" />
        </g>
        <g display={mostra(mood === "sus")} fill="#0D0E0B">
          <rect x="9" y="15" width="3" height="1" />
        </g>
        <g display={mostra(mood === "wow")} fill="#0D0E0B">
          <rect x="9" y="14" width="2" height="2" />
        </g>
      </svg>
    </div>
  );
}
