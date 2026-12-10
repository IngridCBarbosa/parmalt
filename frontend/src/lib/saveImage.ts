// Entregar uma imagem gerada pelo app ao celular de quem está usando.
//
// No celular, o caminho para a galeria é a folha de compartilhar do próprio
// sistema (navigator.share com arquivo): ela é que oferece "Salvar imagem",
// "Salvar em Arquivos" ou mandar para alguém. No computador, ou onde a folha
// não aceita arquivo, sobra o download comum.

export type SaveOutcome = "shared" | "downloaded" | "cancelled";

/**
 * Oferece a imagem para salvar. Devolve por onde foi, porque o aviso na tela
 * muda: no caminho da folha o próprio sistema já dá o retorno, no download é
 * o app que precisa dizer onde o arquivo foi.
 */
export async function saveImage(blob: Blob, fileName: string): Promise<SaveOutcome> {
  const file = new File([blob], fileName, { type: blob.type });

  // canShare com arquivo é a única pergunta confiável: há navegador com
  // navigator.share que não aceita arquivo nenhum.
  if (typeof navigator.canShare === "function" && navigator.canShare({ files: [file] })) {
    try {
      await navigator.share({ files: [file], title: "Amigo secreto" });
      return "shared";
    } catch (error) {
      // Fechar a folha sem escolher nada não é erro: a pessoa desistiu.
      if (error instanceof DOMException && error.name === "AbortError") {
        return "cancelled";
      }
      // Qualquer outra falha na folha cai no download, abaixo.
    }
  }

  download(blob, fileName);
  return "downloaded";
}

function download(blob: Blob, fileName: string): void {
  const url = URL.createObjectURL(blob);

  const link = document.createElement("a");
  link.href = url;
  link.download = fileName;
  document.body.append(link);
  link.click();
  link.remove();

  // Revogar na hora corta o download em alguns navegadores: o endereço ainda
  // está sendo lido quando o clique termina.
  window.setTimeout(() => URL.revokeObjectURL(url), 10_000);
}
