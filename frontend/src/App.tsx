// As rotas do app.
//
// O endereço espelha o produto: o link que se compartilha é /s/{token}, o
// mesmo token que a API devolve na criação do grupo. Id nunca vai na URL.

import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom";

import { ComingSoon } from "./screens/ComingSoon";
import { Home } from "./screens/Home";
import { JoinGroup } from "./screens/JoinGroup";
import { DrawFriend } from "./screens/DrawFriend";
import { PickParticipant } from "./screens/PickParticipant";
import { ShowResult } from "./screens/ShowResult";

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Home />} />

        {/* Participar: colar o link, escolher o próprio nome, sortear. */}
        <Route path="/entrar" element={<JoinGroup />} />
        <Route path="/s/:token" element={<PickParticipant />} />
        <Route path="/s/:token/sortear" element={<DrawFriend />} />
        <Route path="/s/:token/resultado" element={<ShowResult />} />

        {/* Criar: dados do grupo, participantes, link pronto. */}
        <Route path="/novo" element={<ComingSoon title="Novo sorteio" />} />
        <Route path="/novo/pessoas" element={<ComingSoon title="Participantes" />} />
        <Route path="/novo/link" element={<ComingSoon title="Link pronto" />} />

        {/* Qualquer outro endereço volta para o início. */}
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </BrowserRouter>
  );
}
