# 0018 — Apagar é marcar e publicar um evento, e os outros agregados reagem a ele

- **Status:** Aceita; sem código ainda, porque o app não tem o gesto de apagar ficha
- **Data:** 2026-12-23

## Contexto

O golpe em aberto aponta para a ficha de quem ataca e a de quem apanha, e a fila
aponta para as fichas também. Se uma ficha saísse do banco, o ✓ do mestre não
teria de onde tirar o dano, e o golpe só sairia da mesa cancelado à mão.

Hoje nenhum gesto apaga ficha. Apagar a conta só a marca, e as fichas dela
continuam nas mesas ([0012](0012-a-conta-apagada-fica-marcada.md)). Esta decisão
diz como será quando o gesto existir.

## Decisão

1. **Apagar a ficha a MARCA, e não tira a linha**, como a conta.
2. **A marca publica um evento**, depois do commit
   ([0002](0002-comando-numa-transacao-publica-evento-depois-do-commit.md)).
3. **Os outros agregados reagem ao evento**, cada um com o comando dele: a ficha
   não conhece a mesa, nem grava nela. É consistência EVENTUAL: entre a marca e
   a reação, a mesa ainda mostra o que apontava para a ficha.
4. **A sessão retira o golpe em aberto** que tem a ficha de um dos lados. Ele
   não aconteceu, e quem atacou recebe de volta o que pagou, como no
   cancelamento. O golpe encerrado fica: ele já aconteceu.

## Consequências

- É a primeira vez que um evento provoca uma GRAVAÇÃO. Hoje ele só acorda a tela,
  que relê o banco, e a notícia perdida se conserta na próxima. A reação perdida
  deixaria o golpe na mesa para sempre, e o barramento vive em memória e descarta
  quando a fila enche. O escopo que fizer o gesto decide como a reação sobrevive
  a isso.
- O que a fila e o mapa fazem com a ficha apagada também é desse escopo.

## Caminhos não tomados

- **Apagar a ficha e limpar as mesas na mesma transação**: a ficha teria de
  conhecer cada lugar que aponta para ela, e cada um novo seria mais um para
  lembrar.
- **O ✓ tratar a ficha apagada**: o golpe ficaria na mesa até o mestre tocar
  nele, e cada gesto precisaria da mesma pergunta.
