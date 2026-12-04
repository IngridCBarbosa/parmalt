// Casca do projeto. As telas de verdade (criar, participar, resultado) ainda
// não existem; o que esta tela faz é provar que o frontend alcança a API.

import { useEffect, useState } from "react";

import { apiUrl, health } from "./api/client";

type Status =
  | { state: "checking" }
  | { state: "online"; time: string }
  | { state: "offline"; message: string };

const telas = [
  { nome: "Criar grupo", rota: "POST /api/v1/groups" },
  { nome: "Participar", rota: "GET /api/v1/groups/{token}" },
  { nome: "Sortear", rota: "POST /api/v1/groups/{token}/draw" },
  { nome: "Rever resultado", rota: "GET /api/v1/groups/{token}/result" },
];

export default function App() {
  const [status, setStatus] = useState<Status>({ state: "checking" });

  useEffect(() => {
    // Evita atualizar o estado depois que o componente saiu da tela.
    let ativo = true;

    health()
      .then((resposta) => {
        if (ativo) {
          setStatus({ state: "online", time: resposta.time });
        }
      })
      .catch((erro: unknown) => {
        if (ativo) {
          setStatus({
            state: "offline",
            message: erro instanceof Error ? erro.message : String(erro),
          });
        }
      });

    return () => {
      ativo = false;
    };
  }, []);

  return (
    <main className="shell">
      <header>
        <p className="eyebrow">parmalt</p>
        <h1>Amigo secreto</h1>
        <p className="lede">
          Projeto base do frontend. React com TypeScript, sem tela nenhuma ainda — só a
          ligação com a API funcionando.
        </p>
      </header>

      <section className="painel">
        <h2>API</h2>
        <p className="endereco">{apiUrl}</p>

        {status.state === "checking" && <p className="estado checando">Verificando…</p>}

        {status.state === "online" && (
          <p className="estado online">
            No ar. Respondeu às {new Date(status.time).toLocaleTimeString("pt-BR")}.
          </p>
        )}

        {status.state === "offline" && (
          <div className="estado offline">
            <p>Não respondeu: {status.message}</p>
            <p className="dica">
              Se o console do navegador acusar CORS, falta liberar{" "}
              <code>http://localhost:5173</code> na variável <code>CORS_ORIGINS</code> do
              serviço no Render.
            </p>
          </div>
        )}
      </section>

      <section className="painel">
        <h2>Telas a construir</h2>
        <ul className="telas">
          {telas.map((tela) => (
            <li key={tela.rota}>
              <span className="nome">{tela.nome}</span>
              <code>{tela.rota}</code>
            </li>
          ))}
        </ul>
      </section>
    </main>
  );
}
