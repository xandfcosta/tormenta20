# 0006 — As cenas são renderizadas no servidor, e a regra tem um lugar só

- **Status:** Aceita
- **Data:** registrada em 2026-12-17, a partir do `CLAUDE.md`; a decisão é anterior

## Contexto

Houve uma SPA em SolidJS (`frontend/`) e um motor compilado para WASM que
rodava no navegador. A regra do jogo existia, assim, em mais de um lugar de
execução, e a tela dependia de um cliente que repetia o que o servidor sabia.

## Decisão

As cenas são `.templ` renderizadas no servidor e servidas com Datastar; o
navegador recebe HTML e sinais, e as ilhas de JS ficam só onde o gesto de
ponteiro pede. A regra mora no Go do servidor, e em nenhum outro lugar.

## Consequências

- Um processo serve tudo: a API, as cenas e os estáticos.
- O que a tela mostra é o que o servidor decidiu; não há segunda cópia da
  regra a manter em dia.
- O tempo real é por SSE: a mutação sobe por requisição, e a cena desce pelo
  fluxo (ver [infra.md](../engine-go/docs/infra.md)).

## Caminhos não tomados

- **A SPA em SolidJS**: saiu; a tela passou a ser do servidor.
- **O motor em WASM no navegador**: saiu; a regra tem um lugar só.
