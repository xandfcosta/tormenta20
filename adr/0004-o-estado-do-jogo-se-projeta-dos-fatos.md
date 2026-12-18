# 0004 — O estado do jogo se projeta dos fatos, e o comando decide sobre a linha do tempo refeita

- **Status:** Aceita
- **Data:** 2026-12-17

## Contexto

É o Event Sourcing deste projeto. O "evento" da literatura aqui se chama
**fato**; o evento do barramento é outra coisa (ver [0005](0005-nomes-de-comando-leitura-fato-e-evento.md)).

O diário existe e grava fatos em três linhas do tempo: a da sessão, a de cada
aba do tabuleiro e a de cada personagem. Mas só a ficha decide pelos fatos: o
comando dela refaz a ficha a partir do último retrato, decide sobre ela, e as
tabelas da ficha ficaram só para a leitura. A sessão grava o fato junto da
projeção, mas decide pela projeção; o fato do tabuleiro é a diferença da
projeção; e o replay das duas só roda em teste. A campanha (as regras e as
melhorias da mesa, os lugares, o elenco, os membros), as contas, e o status, o
título e as notas da sessão não têm fato nenhum.

## Decisão

1. **O estado do JOGO sai de fatos**: a ficha, a sessão (com status, título e
   notas), o tabuleiro e a campanha (com as regras e as melhorias da mesa, os
   lugares, o elenco e os membros).
2. **O comando decide sobre o estado refeito da linha do tempo**, a partir do
   último retrato, como a ficha já faz. A projeção serve à leitura e não entra
   na decisão.
3. **A projeção se grava no mesmo commit do fato, pela mesma função que
   refaz** (na ficha, o `rowChangesOf`): refazer e gravar ficam iguais por
   construção, e não por teste.
4. **O fato grava o RESULTADO** — o id sorteado, o dado rolado —, e não o
   pedido: refazer um pedido antigo com a regra de hoje reescreveria o passado.
   O `kind` é contrato: formato novo e incompatível ganha `kind` novo.
5. **A concorrência se confere pela posição**: o `UNIQUE (timeline, position)`
   recusa o comando que outro gravou no meio.
6. **Cada linha do tempo tem retrato** a cada tantos fatos, para refazer não
   ler desde o começo.
7. **As contas não têm fato**: usuários, convites e troca de senha seguem como
   comandos em transação, com evento (ver [0002](0002-comando-numa-transacao-publica-evento-depois-do-commit.md)).

## Consequências

- O fato deixa de ser registro e passa a ser a verdade: apagar a projeção e
  refazê-la dos fatos dá o mesmo estado.
- A sessão, o tabuleiro e a campanha precisam de retrato, e o replay deles sai
  do teste para o comando.
- Refazer custa por fato aplicado; o retrato é o que limita esse custo, e o
  intervalo dele se mede, não se chuta.
- Onde o código ainda não segue: a ficha e a campanha decidem pela linha do
  tempo; a sessão e o tabuleiro decidem pela projeção, e o status, o título e
  as notas da sessão ainda não têm fato.

## Caminhos não tomados

- **Decidir pela projeção dentro da transação**: é seguro, porque a projeção
  só muda junto do fato, e é mais barato. Mas o fato vira registro, e não
  verdade, e a ficha ficaria a exceção do padrão.
- **Fatos para as contas**: o diário só cresce; o hash da senha e o token do
  convite não se apagam dele, e apagar uma conta esbarraria nele.
- **Fato só onde já existe**: a campanha não se refaria pela linha do tempo, e
  o padrão teria duas formas de estado no jogo.
- **Gravar o pedido em vez do resultado**: o replay com a regra de hoje
  mudaria o que já aconteceu na mesa.
