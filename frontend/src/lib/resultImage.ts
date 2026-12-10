// A imagem do resultado, desenhada pelo próprio app.
//
// Navegador não tira print: nenhuma API da web captura a tela do celular, e
// nem deveria — qualquer página poderia fotografar o que estiver aberto. O
// que dá para fazer é melhor que um print: desenhar a imagem do resultado num
// canvas e entregá-la ao celular, que então oferece "Salvar imagem" na folha
// de compartilhar. Sai uma imagem 1080x1350 (4:5, o formato de story), sem a
// barra do navegador e sem o resto da tela.
//
// Tudo é desenhado aqui, sem biblioteca: são retângulos e texto, e o estilo
// pixelado do app não pede mais que isso.

import { linkHost } from "./linkToken";

/** O tamanho da imagem: 4:5, que é o que celular e rede social gostam. */
const width = 1080;
const height = 1350;

/** A margem interna, e o passo da grade de fundo — a mesma do app, em escala. */
const padding = 80;
const gridStep = 90;

const colors = {
  background: "#0d0e0b",
  grid: "#181a14",
  card: "#161813",
  cardLine: "#2c3027",
  text: "#f1f5e6",
  muted: "#a3aa95",
  lime: "#c8f53a",
};

const sans = '"Inter Tight", system-ui, sans-serif';
const pixel = '"Silkscreen", monospace';

/** O que entra na imagem. É o mesmo que a tela mostra, nada além. */
export interface ResultImageData {
  participantName: string;
  friendName: string;
  groupName: string;
  value: string;
  exchangeDay: string;
  /** O SVG do presente já desenhado na tela, para reaproveitar o traço. */
  giftSvg?: SVGSVGElement | null;
}

/**
 * Desenha a imagem e devolve o PNG. Lança se o navegador não der um contexto
 * 2D — quem chama mostra a instrução de print à mão nesse caso.
 */
export async function drawResultImage(data: ResultImageData): Promise<Blob> {
  await loadFonts();

  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;

  const ctx = canvas.getContext("2d");
  if (ctx === null) {
    throw new Error("canvas 2d is not available");
  }

  drawBackground(ctx);

  let y = padding + 60;
  y = drawEyebrow(ctx, `${data.participantName.toUpperCase()}, VOCÊ TIROU`, y);
  y = drawFriendName(ctx, data.friendName, y);
  y = await drawGift(ctx, data.giftSvg ?? null, y);
  y = drawGroupCard(ctx, data, y);
  drawFooter(ctx, y);

  return toPng(canvas);
}

/**
 * Pede as fontes antes de desenhar: o canvas não espera por fonte que ainda
 * está chegando, ele desenha com a de sistema e pronto.
 */
async function loadFonts(): Promise<void> {
  try {
    await Promise.all([
      document.fonts.load('700 120px "Inter Tight"'),
      document.fonts.load('600 36px "Inter Tight"'),
      document.fonts.load('400 32px "Silkscreen"'),
    ]);
  } catch {
    // Sem a fonte certa a imagem sai com a do sistema. Melhor que não sair.
  }
}

function drawBackground(ctx: CanvasRenderingContext2D): void {
  ctx.fillStyle = colors.background;
  ctx.fillRect(0, 0, width, height);

  ctx.fillStyle = colors.grid;
  for (let x = 0; x <= width; x += gridStep) {
    ctx.fillRect(x, 0, 3, height);
  }
  for (let y = 0; y <= height; y += gridStep) {
    ctx.fillRect(0, y, width, 3);
  }
}

function drawEyebrow(ctx: CanvasRenderingContext2D, text: string, y: number): number {
  ctx.font = `400 32px ${pixel}`;
  ctx.fillStyle = colors.lime;
  ctx.textBaseline = "alphabetic";
  // A fonte de pixel é larga: nome comprido estouraria a margem.
  ctx.fillText(cut(ctx, text, width - padding * 2), padding, y);
  return y + 40;
}

/**
 * O nome sorteado, do tamanho que couber: nome curto fica enorme, nome longo
 * diminui até caber na largura da imagem.
 */
function drawFriendName(ctx: CanvasRenderingContext2D, name: string, y: number): number {
  const available = width - padding * 2;

  let size = 170;
  do {
    ctx.font = `700 ${size}px ${sans}`;
    if (ctx.measureText(name).width <= available) {
      break;
    }
    size -= 6;
  } while (size > 70);

  ctx.fillStyle = colors.lime;
  ctx.textBaseline = "top";
  ctx.fillText(name, padding, y);

  return y + size * 1.05;
}

/**
 * O presente, reaproveitado do SVG que já está na tela: assim o traço é o
 * mesmo, sem copiar a geometria para cá. Se o navegador recusar a conversão,
 * a imagem sai sem ele — é enfeite, não informação.
 */
async function drawGift(
  ctx: CanvasRenderingContext2D,
  svg: SVGSVGElement | null,
  y: number,
): Promise<number> {
  if (svg === null) {
    return y + 20;
  }

  const giftWidth = 360;
  const giftHeight = giftWidth * 1.25;

  try {
    const image = await svgToImage(svg);
    ctx.drawImage(image, (width - giftWidth) / 2, y + 20, giftWidth, giftHeight);
    return y + giftHeight + 50;
  } catch {
    return y + 20;
  }
}

/** O cartão do combinado: grupo, valor e dia da troca. */
function drawGroupCard(
  ctx: CanvasRenderingContext2D,
  data: ResultImageData,
  y: number,
): number {
  const cardHeight = 260;
  const cardWidth = width - padding * 2;

  ctx.fillStyle = colors.card;
  ctx.strokeStyle = colors.cardLine;
  ctx.lineWidth = 4;
  fillRoundedRect(ctx, padding, y, cardWidth, cardHeight, 32);

  const left = padding + 44;
  let line = y + 50;

  ctx.textBaseline = "top";
  ctx.font = `400 22px ${pixel}`;
  ctx.fillStyle = colors.muted;
  ctx.fillText("GRUPO", left, line);

  line += 34;
  ctx.font = `600 40px ${sans}`;
  ctx.fillStyle = colors.text;
  ctx.fillText(cut(ctx, data.groupName, cardWidth - 88), left, line);

  line += 70;
  const half = cardWidth / 2;
  for (const [label, value, offset] of [
    ["VALOR", data.value, 0],
    ["TROCA", data.exchangeDay, half - 44],
  ] as const) {
    ctx.font = `400 22px ${pixel}`;
    ctx.fillStyle = colors.muted;
    ctx.fillText(label, left + offset, line);

    ctx.font = `600 36px ${sans}`;
    ctx.fillStyle = colors.text;
    ctx.fillText(cut(ctx, value, half - 88), left + offset, line + 32);
  }

  return y + cardHeight + 60;
}

/** O rodapé: o aviso de segredo e a marca, sempre colados na base. */
function drawFooter(ctx: CanvasRenderingContext2D, _y: number): void {
  ctx.textAlign = "center";
  ctx.textBaseline = "alphabetic";

  ctx.font = `400 26px ${pixel}`;
  ctx.fillStyle = colors.text;
  ctx.fillText("PSIU! É SEGREDO.", width / 2, height - padding - 70);

  // O domínio de verdade do app, o mesmo dos links: a imagem é feita para
  // ser mandada adiante, e quem a receber tem de saber onde achar isto.
  ctx.font = `700 30px ${sans}`;
  ctx.fillStyle = colors.muted;
  ctx.fillText(linkHost, width / 2, height - padding - 10);

  ctx.textAlign = "left";
}

/** Corta o texto com reticências quando ele não cabe na largura dada. */
function cut(ctx: CanvasRenderingContext2D, text: string, available: number): string {
  if (ctx.measureText(text).width <= available) {
    return text;
  }

  let cutAt = text.length;
  while (cutAt > 1 && ctx.measureText(`${text.slice(0, cutAt)}…`).width > available) {
    cutAt -= 1;
  }
  return `${text.slice(0, cutAt)}…`;
}

/** Retângulo de cantos redondos, com volta para navegador sem roundRect. */
function fillRoundedRect(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  w: number,
  h: number,
  radius: number,
): void {
  ctx.beginPath();
  if (typeof ctx.roundRect === "function") {
    ctx.roundRect(x, y, w, h, radius);
  } else {
    ctx.rect(x, y, w, h);
  }
  ctx.fill();
  ctx.stroke();
}

/**
 * Transforma o SVG da tela numa imagem que o canvas aceita desenhar.
 *
 * O SVG da tela tem width e height em 100%, que só querem dizer algo
 * dentro da página. Solto, ele precisa de tamanho em pixels: sem isso há
 * navegador que recusa carregar a imagem. A proporção é a do viewBox
 * (20x25), a mesma que o componente usa.
 */
function svgToImage(svg: SVGSVGElement): Promise<HTMLImageElement> {
  const standalone = svg.cloneNode(true) as SVGSVGElement;
  standalone.setAttribute("width", "400");
  standalone.setAttribute("height", "500");

  const markup = new XMLSerializer().serializeToString(standalone);
  const url = URL.createObjectURL(new Blob([markup], { type: "image/svg+xml" }));

  return new Promise((resolve, reject) => {
    const image = new Image();
    image.onload = () => {
      URL.revokeObjectURL(url);
      resolve(image);
    };
    image.onerror = () => {
      URL.revokeObjectURL(url);
      reject(new Error("could not rasterize the gift"));
    };
    image.src = url;
  });
}

/** O PNG do que foi desenhado. */
function toPng(canvas: HTMLCanvasElement): Promise<Blob> {
  return new Promise((resolve, reject) => {
    canvas.toBlob((blob) => {
      if (blob === null) {
        reject(new Error("could not encode the image"));
        return;
      }
      resolve(blob);
    }, "image/png");
  });
}
