# 0005 — Comando e leitura moram em dois tipos por assunto, e cada peça do CQRS tem uma forma de nome

- **Status:** Aceita
- **Data:** 2026-12-17

## Contexto

Os nomes não dizem de que lado do CQRS uma coisa está. No mesmo tipo do
`app/boards`, `NewPlace` (que grava) mora ao lado de `Places` (que lê); no
`app/campaign`, `Rename` mora ao lado de `InviteOf`. A ficha chama os
comandos dela de `Plays`, e a leitura não tem forma: `Load`, `LoadRebuilt`,
`LoadView`, `InviteOf`, `Places`. (Na campanha, `NewPlace` e `InviteOf` não
existem mais: a divisão desta decisão os fez `campaign.Commands.CreatePlace` e
`campaign.Reads.Invite`.)

O vocabulário já estava quase todo assentado no glossário. Mas "gesto" é o nome
corrente do comando sem ter linha lá, e "evento" e "fato" são coisas
diferentes que a literatura chama pelo mesmo nome.

## Decisão

**O vocabulário é o do [GLOSSARY.md](../GLOSSARY.md)**, e é assim que ele
corresponde ao da literatura:

| aqui | na literatura | o que é |
|---|---|---|
| comando | command | o pedido que muda estado, numa transação |
| lote | — | uma sequência de comandos, cada um tudo-ou-nada |
| leitura | query | o pedido que só lê, do pool de leitura |
| fato | event (do Event Sourcing) | o que aconteceu, gravado no diário |
| evento | notification | a notícia que acorda quem está olhando, sem estado |
| linha do tempo | stream | os fatos de um personagem, uma sessão ou uma aba |
| projeção | read model | o estado que se lê, refeito dos fatos |

**Cada assunto do `app/` tem dois tipos**: o de comandos (Commands), que
recebe só a transação do comando, e o de leituras (Reads), que recebe só o pool
de leitura. Um método não escolhe o lado: o tipo em que ele mora escolhe, e o
compilador recusa o comando que tenta ler pelo pool ou a leitura que tenta
gravar.

**As formas de nome:**

- **comando**: verbo no imperativo, como método do tipo de comandos —
  `Rename`, `EnterStance`, `PassTurn`;
- **fato**: o nome do jogo, no particípio — `StanceEntered`, `TurnPassed`;
- **evento**: o alvo e o que aconteceu com ele — `CharacterChanged`,
  `MemberSeated`;
- **leitura**: o substantivo do que ela devolve, sem `Get`, `Load` nem
  `Fetch`, como método do tipo de leituras — `Places`, `Invite`.

## Consequências

- Quem lê a chamada sabe o lado sem abrir o método: o receptor diz se aquilo
  grava.
- "Gesto" sai da prosa nova; o termo é **comando**. O nome que já existe no
  código (`GestureTx`) troca quando a fatia que mexe nele passar, como em
  "Renomear ao encontrar" do [CLAUDE.md](../CLAUDE.md).
- Os tipos que hoje misturam os dois lados se dividem, e os comandos da ficha
  (`Plays`) passam a ser o tipo de comandos dela, na fatia de cada superfície.

## Caminhos não tomados

- **O comando como struct entregue a um despachante**: é a forma da
  literatura, e facilita log e lote, mas acrescenta uma camada que todos os
  comandos da ficha teriam de atravessar, sem um segundo consumidor que a pague.
- **Prefixo no método** (Cmd, Query): repete o que o receptor já diz.
- **Duas pastas por assunto**: dobra os pacotes, e o que é comum aos dois lados
  vira um terceiro.
- **O vocabulário da literatura** (o fato passa a se chamar evento, e o evento,
  notificação): renomearia o diário, os `kind` e o pacote `events`, e inverteria
  o glossário, sem mudar o que nenhum deles faz.
- **"Gesto" como termo oficial**: mais perto da língua da mesa, mais longe da
  literatura e do que o código novo vai chamar de comando.
