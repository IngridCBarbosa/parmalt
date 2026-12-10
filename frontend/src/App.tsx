// As rotas do app.
//
// O endereço espelha o produto: o link que se compartilha é /s/{token}, o
// mesmo token que a API devolve na criação do grupo. Id nunca vai na URL.

import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom";

import { GroupLink } from "./screens/GroupLink";
import { Home } from "./screens/Home";
import { JoinGroup } from "./screens/JoinGroup";
import { DrawFriend } from "./screens/DrawFriend";
import { NewGroup } from "./screens/NewGroup";
import { NewGroupInfo } from "./screens/NewGroupInfo";
import { NewGroupPeople } from "./screens/NewGroupPeople";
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

        {/* Criar: os dois passos dividem o rascunho, por isso a rota que os
            envolve. O grupo só nasce no fim do segundo. */}
        <Route path="/novo" element={<NewGroup />}>
          <Route index element={<NewGroupInfo />} />
          <Route path="pessoas" element={<NewGroupPeople />} />
        </Route>

        {/* Link pronto. Fica fora do rascunho: o grupo já existe, e o token
            no endereço é o que sobra se tudo o mais se perder. */}
        <Route path="/novo/link/:token" element={<GroupLink />} />

        {/* Qualquer outro endereço volta para o início. */}
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </BrowserRouter>
  );
}
