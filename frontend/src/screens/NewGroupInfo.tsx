// Primeiro passo de criar: o que o grupo é.
//
// Nada daqui vai para a API ainda — o grupo só nasce no "Gerar link" da tela
// seguinte. Aqui é só o combinado que todo mundo vai ver ao entrar pelo link:
// o nome, quanto gastar e quando trocar.

import { useState } from "react";
import { useNavigate } from "react-router-dom";

import { Gift } from "../components/Gift";
import { TopBar } from "../components/TopBar";
import { Alert, ArrowRight } from "../components/icons";
import { maxGroupNameLength, today, useNewGroupDraft, valueChips } from "../lib/newGroup";

export function NewGroupInfo() {
  const navigate = useNavigate();
  const { draft, patch } = useNewGroupDraft();

  const [nameError, setNameError] = useState("");

  function next() {
    if (draft.name.trim() === "") {
      setNameError("Dê um nome pro grupo. É assim que todo mundo vai reconhecê-lo.");
      return;
    }
    setNameError("");
    navigate("/novo/pessoas");
  }

  const invalid = nameError !== "";

  return (
    <main className="tela com-barra">
      <TopBar title="NOVO SORTEIO" step="1/2" backTo="/" />

      <h2 style={{ margin: 0, fontSize: 38, lineHeight: 1, letterSpacing: "-.04em", fontWeight: 700 }}>
        Monte o <span style={{ color: "var(--lima)" }}>grupo</span>
      </h2>
      <p style={{ margin: "12px 0 0", fontSize: 15, lineHeight: 1.45, color: "var(--apagado)" }}>
        Essas informações aparecem pra todo mundo que entrar pelo link.
      </p>

      <form
        onSubmit={(event) => {
          event.preventDefault();
          next();
        }}
        style={{ marginTop: 28, display: "flex", flexDirection: "column", gap: 24 }}
      >
        <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
          <label htmlFor="nome-grupo" style={{ fontSize: 14, fontWeight: 600 }}>
            Nome do grupo
          </label>
          <input
            id="nome-grupo"
            value={draft.name}
            onChange={(event) => {
              patch({ name: event.target.value });
              setNameError("");
            }}
            placeholder="Ex.: Amigo secreto da firma"
            maxLength={maxGroupNameLength}
            autoComplete="off"
            aria-invalid={invalid}
            aria-describedby={invalid ? "nome-grupo-erro" : undefined}
            style={{
              height: 56,
              boxSizing: "border-box",
              borderRadius: 14,
              border: `2px solid ${invalid ? "var(--coral)" : "var(--linha)"}`,
              background: "var(--cartao)",
              color: "var(--texto)",
              padding: "0 14px",
              fontSize: 16,
            }}
          />
          {invalid && (
            <div
              id="nome-grupo-erro"
              role="alert"
              style={{
                display: "flex",
                gap: 8,
                color: "var(--coral-clara)",
                fontSize: 14,
                lineHeight: 1.4,
              }}
            >
              <Alert size={14} style={{ flex: "none", marginTop: 2 }} />
              <span>{nameError}</span>
            </div>
          )}
        </div>

        <fieldset
          style={{
            border: 0,
            margin: 0,
            padding: 0,
            display: "flex",
            flexDirection: "column",
            gap: 8,
          }}
        >
          <legend style={{ padding: 0, marginBottom: 8, fontSize: 14, fontWeight: 600 }}>
            Valor sugerido{" "}
            <span style={{ color: "var(--apagado)", fontWeight: 400 }}>(opcional)</span>
          </legend>
          <div
            style={{
              display: "grid",
              gridTemplateColumns: "repeat(4, minmax(0, 1fr))",
              gap: 8,
            }}
          >
            {valueChips.map((chip) => {
              const picked = draft.valueChip === chip.label;
              return (
                <button
                  key={chip.label}
                  type="button"
                  // Tocar no chip marcado desmarca: sem isso não haveria como
                  // voltar atrás, já que o campo é opcional e começa marcado.
                  onClick={() => patch({ valueChip: picked ? "" : chip.label })}
                  aria-pressed={picked}
                  style={{
                    height: 48,
                    borderRadius: 14,
                    border: `2px solid ${picked ? "var(--lima)" : "var(--linha)"}`,
                    background: picked ? "var(--lima)" : "var(--cartao)",
                    color: picked ? "var(--ink)" : "var(--texto)",
                    fontSize: 15,
                    fontWeight: 600,
                    padding: 0,
                  }}
                >
                  {chip.label}
                </button>
              );
            })}
          </div>
        </fieldset>

        <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
          <label htmlFor="data-troca" style={{ fontSize: 14, fontWeight: 600 }}>
            Data da troca <span style={{ color: "var(--apagado)", fontWeight: 400 }}>(opcional)</span>
          </label>
          <input
            id="data-troca"
            type="date"
            value={draft.exchangeDate}
            // Dia que já passou é sempre engano de digitação (o ano errado,
            // quase sempre). O protótipo não trava; a API aceita qualquer dia.
            min={today()}
            onChange={(event) => patch({ exchangeDate: event.target.value })}
            style={{
              height: 56,
              boxSizing: "border-box",
              borderRadius: 14,
              border: "2px solid var(--linha)",
              background: "var(--cartao)",
              color: "var(--texto)",
              padding: "0 14px",
              fontSize: 16,
              colorScheme: "dark",
            }}
          />
        </div>
      </form>

      <div style={{ marginTop: 28, display: "flex", gap: 14, alignItems: "flex-end" }}>
        <Gift mood="happy" size={72} />
        <p
          className="px"
          style={{
            flex: 1,
            margin: "0 0 10px",
            background: "var(--superficie)",
            padding: "12px 14px",
            fontSize: 14,
            lineHeight: 1.4,
            color: "var(--texto-suave)",
          }}
        >
          O valor e a data aparecem no resultado de cada pessoa — e no print.
        </p>
      </div>

      <div style={{ marginTop: "auto", paddingTop: 20 }}>
        <button
          type="button"
          onClick={next}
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
          Continuar
          <ArrowRight size={20} />
        </button>
      </div>
    </main>
  );
}
