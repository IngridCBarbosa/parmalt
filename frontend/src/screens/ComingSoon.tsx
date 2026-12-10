// Marcador das telas que ainda não foram construídas.
//
// Existe para a navegação funcionar enquanto o app é feito por partes: o
// botão leva a algum lugar, e esse lugar diz honestamente o que falta.

import { Link } from "react-router-dom";

import { Gift } from "../components/Gift";

interface ComingSoonProps {
  title: string;
}

export function ComingSoon({ title }: ComingSoonProps) {
  return (
    <main className="tela" style={{ alignItems: "center", justifyContent: "center", gap: 20, textAlign: "center" }}>
      <Gift mood="sus" size={120} />
      <p className="pf" style={{ margin: 0, fontSize: 12, color: "var(--lima)" }}>
        EM CONSTRUÇÃO
      </p>
      <h1 style={{ margin: 0, fontSize: 32, lineHeight: 1, letterSpacing: "-.03em" }}>{title}</h1>
      <p style={{ margin: 0, fontSize: 15, color: "var(--apagado)", maxWidth: 280 }}>
        Esta tela ainda não foi construída.
      </p>
      <Link
        to="/"
        style={{
          height: 56,
          padding: "0 24px",
          display: "flex",
          alignItems: "center",
          borderRadius: 18,
          border: "2px solid var(--linha-clara)",
          background: "var(--cartao)",
          color: "var(--texto)",
          fontSize: 16,
          fontWeight: 600,
          textDecoration: "none",
        }}
      >
        Voltar ao início
      </Link>
    </main>
  );
}
