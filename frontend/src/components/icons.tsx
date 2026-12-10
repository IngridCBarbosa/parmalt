// Ícones em pixel art, do protótipo. Todos desenhados numa grade de 12x12
// com shapeRendering="crispEdges" — é o que mantém a borda dura.
//
// Cada um herda a cor de quem o contém (fill="currentColor"), menos onde o
// protótipo pede o verde explicitamente.

interface IconProps {
  size?: number;
  color?: string;
  className?: string;
  style?: React.CSSProperties;
}

function Base({ size = 16, color = "currentColor", className, style, children }: IconProps & { children: React.ReactNode }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 12 12"
      shapeRendering="crispEdges"
      fill={color}
      aria-hidden="true"
      className={className}
      style={style}
    >
      {children}
    </svg>
  );
}

/** Seta para a direita: ação que avança. */
export function ArrowRight(props: IconProps) {
  return (
    <Base {...props}>
      <rect x="1" y="5" width="9" height="2" />
      <rect x="9" y="5" width="2" height="2" />
      <rect x="7" y="3" width="2" height="2" />
      <rect x="7" y="7" width="2" height="2" />
      <rect x="5" y="1" width="2" height="2" />
      <rect x="5" y="9" width="2" height="2" />
    </Base>
  );
}

/** Seta para a esquerda: voltar. */
export function ArrowLeft(props: IconProps) {
  return (
    <Base {...props}>
      <rect x="2" y="5" width="9" height="2" />
      <rect x="1" y="5" width="2" height="2" />
      <rect x="3" y="3" width="2" height="2" />
      <rect x="3" y="7" width="2" height="2" />
      <rect x="5" y="1" width="2" height="2" />
      <rect x="5" y="9" width="2" height="2" />
    </Base>
  );
}

/** Mais: adicionar. */
export function Plus(props: IconProps) {
  return (
    <Base {...props}>
      <rect x="5" y="1" width="2" height="10" />
      <rect x="1" y="5" width="10" height="2" />
    </Base>
  );
}

/** Brilho: marca de festa, usada como enfeite e no botão de gerar link. */
export function Sparkle(props: IconProps) {
  return (
    <Base {...props}>
      <rect x="5" y="0" width="2" height="12" />
      <rect x="0" y="5" width="12" height="2" />
      <rect x="4" y="4" width="4" height="4" />
    </Base>
  );
}

/** Brilho pequeno, de 6x6, para os enfeites soltos. */
export function SparkleSmall({ size = 12, color = "currentColor", style }: IconProps) {
  return (
    <svg width={size} height={size} viewBox="0 0 6 6" shapeRendering="crispEdges" fill={color} aria-hidden="true" style={style}>
      <rect x="2" y="0" width="2" height="6" />
      <rect x="0" y="2" width="6" height="2" />
    </svg>
  );
}

/** Confirmação. */
export function Check(props: IconProps) {
  return (
    <Base {...props}>
      <rect x="1" y="6" width="2" height="2" />
      <rect x="3" y="8" width="2" height="2" />
      <rect x="5" y="6" width="2" height="2" />
      <rect x="7" y="4" width="2" height="2" />
      <rect x="9" y="2" width="2" height="2" />
    </Base>
  );
}

/** Exclamação: erro e aviso. */
export function Alert(props: IconProps) {
  return (
    <Base {...props}>
      <rect x="5" y="1" width="2" height="6" />
      <rect x="5" y="9" width="2" height="2" />
    </Base>
  );
}

/** Prancheta: colar o que está na área de transferência. */
export function Paste(props: IconProps) {
  return (
    <Base {...props}>
      <rect x="2" y="2" width="8" height="1" />
      <rect x="2" y="10" width="8" height="1" />
      <rect x="2" y="2" width="1" height="9" />
      <rect x="9" y="2" width="1" height="9" />
      <rect x="4" y="1" width="4" height="2" />
      <rect x="4" y="5" width="4" height="1" />
      <rect x="4" y="7" width="3" height="1" />
    </Base>
  );
}

/** Presentinho fechado: marca o nome que já foi sorteado. */
export function GiftSmall(props: IconProps) {
  return (
    <Base {...props}>
      <rect x="4" y="1" width="4" height="1" />
      <rect x="3" y="2" width="1" height="3" />
      <rect x="8" y="2" width="1" height="3" />
      <rect x="2" y="5" width="8" height="6" />
    </Base>
  );
}

/** X: remover alguém da lista, fechar. */
export function Close(props: IconProps) {
  return (
    <Base {...props}>
      <rect x="1" y="1" width="2" height="2" />
      <rect x="3" y="3" width="2" height="2" />
      <rect x="5" y="5" width="2" height="2" />
      <rect x="7" y="7" width="2" height="2" />
      <rect x="9" y="9" width="2" height="2" />
      <rect x="9" y="1" width="2" height="2" />
      <rect x="7" y="3" width="2" height="2" />
      <rect x="3" y="7" width="2" height="2" />
      <rect x="1" y="9" width="2" height="2" />
    </Base>
  );
}

/** Seta saindo da caixa: compartilhar o link. */
export function Share(props: IconProps) {
  return (
    <Base {...props}>
      <rect x="5" y="1" width="2" height="7" />
      <rect x="3" y="3" width="2" height="2" />
      <rect x="7" y="3" width="2" height="2" />
      <rect x="1" y="6" width="1" height="5" />
      <rect x="10" y="6" width="1" height="5" />
      <rect x="1" y="10" width="10" height="1" />
    </Base>
  );
}

/** Câmera: o print da tela. */
export function Camera(props: IconProps) {
  return (
    <Base {...props}>
      <rect x="1" y="3" width="10" height="1" />
      <rect x="1" y="10" width="10" height="1" />
      <rect x="1" y="3" width="1" height="8" />
      <rect x="10" y="3" width="1" height="8" />
      <rect x="4" y="1" width="4" height="2" />
      <rect x="5" y="5" width="2" height="1" />
      <rect x="4" y="6" width="1" height="2" />
      <rect x="7" y="6" width="1" height="2" />
      <rect x="5" y="8" width="2" height="1" />
    </Base>
  );
}
