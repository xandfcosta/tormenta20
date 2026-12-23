# 0002 — Todo comando roda numa transação, é tudo-ou-nada, e publica o evento depois do commit

- **Status:** Aceita; o item 3 foi substituído pela [0014](0014-a-transacao-so-grava.md), e o item 5 (o lote) foi
  retirado em 2026-12-23
- **Data:** 2026-12-17

## Contexto

É o lado de ESCRITA do CQRS deste projeto. Os termos (comando, fato,
evento, projeção) são os do [GLOSSARY.md](../GLOSSARY.md).

A infraestrutura já existe: o `journal.GestureTx` abre a transação, um comando
dentro de outro vira ponto de retorno, e o `journal.AfterCommit` e o
`journal.Publish` avisam depois do commit. Mas ela é OPCIONAL: fora da
transação, o caderno que ela entrega é o banco solto, e a gravação acontece em
autocommit sem erro nenhum. A análise do fluxo dos comandos achou o padrão
seguido na ficha, na mesa e no tabuleiro, e não na campanha nem nas contas:

- gravações fora de transação, algumas em dois commits seguidos;
- decisões tomadas sobre uma leitura feita ANTES do `BEGIN`, que outro pedido
  pode ter mudado no meio;
- gravações que a tela mostra sem evento nenhum, e um evento publicado antes do
  commit.

E duas regras de atomicidade: na ficha, o comando recusado desfaz tudo; na
mesa, o `landsInOneCommit` é melhor-esforço de propósito — o `bringParty` põe
quatro personagens na fila, tropeça no quinto, e os quatro ficam.

## Decisão

1. **Todo comando roda em UMA transação**, desenhada pelo caso de uso no
   `app/`. O `serve/` não a abre, com duas bordas declaradas no
   `TestNoPresentationLayerOpensATransaction`: o comando da ficha e o da mesa
   juntam num commit os casos de uso que um pedido chama, e cada caso de uso
   reusa a transação aberta. A conexão abre com `_txlock=immediate`, então a
   trava de escrita é pega no `BEGIN`, e os escritores serializam.
2. **Gravar fora de comando é erro**, e não autocommit: o caderno de escrita
   só existe dentro da transação.
3. **O que decide é lido DENTRO da transação.** Nada lido antes do `BEGIN`
   entra na decisão: nem a linha que o roteador já tinha, nem a checagem de
   dono, nem a de unicidade.
4. **O comando é tudo-ou-nada**: a recusa desfaz o que ele gravou. A recusa é
   tipada (`ErrNotFound`, `ErrForbidden`, `ErrRefused`), nunca número de HTTP.
5. **O gesto do grupo é UM comando**, e não uma sequência deles: descansar,
   expirar, iniciar e encerrar a cena e trazer o grupo para a fila gravam todas
   as fichas e a sessão num commit só. Se uma ficha falha, nada muda, e a recusa
   diz qual foi. Aqui a decisão era o LOTE, em que o que entrou ficava: descansar
   soma ao PV atual, e o segundo clique, dado para alcançar as fichas que
   faltaram, curava de novo quem já tinha dormido.
6. **O evento sai DEPOIS do commit**, para o alvo que o comando mudou: a ficha,
   a sessão, a campanha. Comando recusado que não gravou nada não precisa de
   evento. O que muda só em memória
   também publica, porque o fluxo só redesenha no evento.

## Consequências

- As janelas de concorrência da campanha e das contas fecham: a segunda
  pessoa espera o `BEGIN`, relê e recebe a recusa certa, em vez de gravar
  sobre o que a primeira mudou.
- O `TestEveryWriteTheTableShowsPublishesItsEvent` continua sendo o detector
  da gravação sem evento; a linha de base dele é dívida deste ADR.
- O evento continua só acordando: o fluxo relê o banco. Ele não carrega o
  estado, e não é o fato (ver [0004](0004-o-estado-do-jogo-se-projeta-dos-fatos.md)).
- Onde o código ainda não segue: a campanha, as contas, a remedição das peças
  e os comandos da mesa que ainda passam pelo `landsInOneCommit`, melhor-esforço. O que
  ainda grava fora de comando pede a saída declarada do `journal.GestureTx`, e
  a linha de base do `TestNoWriteOutsideACommandOutgrowsItsBaseline` só
  encolhe.

## Caminhos não tomados

- **Melhor-esforço como regra da mesa**: o padrão teria duas atomicidades,
  conforme a superfície, e o leitor teria de saber em qual está.
- **O lote** (cada ficha por si, com a recusa dizendo onde parou): foi a decisão
  até 2026-12-23. O mestre teria de saber, gesto a gesto, se clicar de novo é
  seguro, e no descanso não era.
- **Transação `DEFERRED` com a checagem no código**: perde para dois pedidos
  simultâneos; o perdedor leva 500 em vez da recusa (está em
  [infra.md](../engine-go/docs/infra.md)).
- **Publicar dentro da transação**: quem acorda relê antes do commit e vê o
  estado velho, ou espera o escritor.
- **O evento carregando o estado**: duas fontes de verdade, e a fila cheia
  perderia estado e não só a notícia.
