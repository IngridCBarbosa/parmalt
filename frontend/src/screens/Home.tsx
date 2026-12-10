// Tela inicial: as duas portas de entrada do app.
//
// Quem recebeu um link normalmente abre direto em /s/{token} e nem passa por
// aqui — esta tela existe para quem abriu o app sem link, ou vai criar um.

import { useNavigate } from "react-router-dom";

import { Gift } from "../components/Gift";
import { ArrowRight, Plus, Sparkle, SparkleSmall } from "../components/icons";

export function Home() {
  const navigate = useNavigate();

  return (
    <main className="tela">
      <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", height: 24 }}>
        <span className="pf" style={{ fontSize: 15, fontWeight: 700 }}>
          amigo<span style={{ color: "var(--lima)" }}>.</span>secreto
        </span>
        <Sparkle size={18} color="var(--lima)" />
      </div>

      <p className="pf" style={{ margin: "40px 0 0", fontSize: 12, color: "var(--lima)" }}>
        SORTEIO SEM PAPELZINHO
      </p>

      <h1
        style={{
          margin: "10px 0 0",
          fontSize: 56,
          lineHeight: 0.94,
          letterSpacing: "-.045em",
          fontWeight: 700,
        }}
      >
        Quem tirou
        <br />
        <span style={{ color: "var(--lima)" }}>quem?</span>
      </h1>

      <div
        style={{
          flex: 1,
          position: "relative",
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          minHeight: 0,
          padding: "24px 0",
        }}
      >
        <Gift mood="happy" size={180} className="bob" />

        <div
          className="px pf"
          style={{
            position: "absolute",
            top: 26,
            right: 0,
            background: "var(--texto)",
            color: "var(--ink)",
            fontSize: 11,
            padding: "10px 12px",
          }}
        >
          BORA SORTEAR?
        </div>

        <Sparkle size={22} color="var(--lima)" style={{ position: "absolute", left: 14, top: 64 }} />
        <SparkleSmall color="var(--texto)" style={{ position: "absolute", right: 36, bottom: 40 }} />
        <SparkleSmall color="var(--texto)" style={{ position: "absolute", left: 40, bottom: 28 }} />
      </div>

      <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
        <button
          type="button"
          onClick={() => navigate("/entrar")}
          className="px"
          style={{
            height: 64,
            width: "100%",
            border: 0,
            background: "var(--lima)",
            color: "var(--ink)",
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            padding: "0 22px",
            fontSize: 18,
            fontWeight: 700,
          }}
        >
          Participar de um sorteio
          <ArrowRight size={20} />
        </button>

        <button
          type="button"
          onClick={() => navigate("/novo")}
          style={{
            height: 64,
            width: "100%",
            borderRadius: 18,
            border: "2px solid var(--linha-clara)",
            background: "var(--cartao)",
            color: "var(--texto)",
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            padding: "0 22px",
            fontSize: 18,
            fontWeight: 600,
          }}
        >
          Criar amigo secreto
          <Plus size={18} color="var(--lima)" />
        </button>

        <p style={{ margin: "4px 0 0", fontSize: 13, color: "var(--apagado)", textAlign: "center" }}>
          Recebeu um link do grupo? Toque em Participar.
        </p>
      </div>
    </main>
  );
}
