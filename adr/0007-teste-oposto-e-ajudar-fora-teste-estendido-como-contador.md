# 0007 — O teste oposto e o ajudar ficam fora; o teste estendido volta como contador do mestre

- **Status:** Aceita
- **Data:** registrada em 2026-12-17, a partir do `CLAUDE.md`; a decisão é anterior

## Contexto

O princípio do [CLAUDE.md](../CLAUDE.md) é "o sistema informa; o mestre
decide": o app dá dado, conta e mapa, e não arbitra. Três regras do livro
pressupõem um veredito dentro do sistema:

- o **teste oposto** e o **ajudar** (p220-221): um jogador escolhe outro, os
  dois rolam, e o sistema anunciaria o vencedor e aplicaria os efeitos em cada
  um;
- o **teste estendido** (p222-223): uma sequência de testes contra uma CD até
  um total de sucessos, com a falha total no caminho.

## Decisão

- O **teste oposto** e o **ajudar** ficam fora de escopo, de propósito. Eles
  pressupõem um turno dentro do sistema, com embate de dados e vencedor
  anunciado, e é exatamente essa a linha. Não se reabrem achando que foram
  esquecidos.
- O **teste estendido** voltou, por decisão do dono, na forma que não cruza a
  linha: um CONTADOR que o mestre abre e alimenta. O jogador rola a perícia como
  em qualquer teste, sem CD nem veredito; o MESTRE marca cada resultado —
  sucesso, sucesso que conta dois, ou falha —, e o app só soma e mostra, às duas
  sessões, quanto falta e o que o livro prevê ao chegar lá.

## Consequências

- O app não compara a rolagem com uma CD, não marca sozinho e não aplica a
  falha total: o que o desfecho causa é o mestre quem diz.
- A pergunta que corta uma fatia continua sendo "ela tira uma decisão do
  mestre?", por mais fiel ao livro que seja.

## Caminhos não tomados

- **O teste oposto e o ajudar como o livro descreve**: o app anunciaria o
  vencedor, e o veredito é do mestre.
- **O teste estendido com a CD e a falha total aplicadas pelo app**: mesma
  razão; o contador entrega a conta sem o julgamento.
