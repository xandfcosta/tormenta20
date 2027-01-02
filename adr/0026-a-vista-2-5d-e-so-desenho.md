# 0026 — A vista 2,5D é só desenho, feita em CSS sobre o mesmo HTML

- **Status:** Aceita
- **Data:** 2027-01-01
- **Ver também:** [0006](0006-cenas-renderizadas-no-servidor.md), [0024](0024-a-altura-do-boneco-e-uma-posicao-na-faixa.md)

## Contexto

A mesa quer ver o mapa como uma mesa de verdade, com miniaturas em pé. Nem todo aparelho sustenta o
desenho, e nem todo mundo gosta dele. O mapa de hoje é HTML do servidor, com camadas de clique e
nome acessível em cada peça.

## Decisão

1. **O 2D é o padrão, e a 2,5D se liga num botão.** A escolha é do aparelho, e o servidor não sabe
   dela.
2. **É o mesmo HTML.** O chão inclina e a peça levanta por CSS, sob uma classe só na cena. Fora dela o
   chão não tem `transform` nenhum.
3. **O ângulo mora só na folha.** O JavaScript lê a matriz pronta do chão e faz a conta inversa, num
   arquivo só (`lib/board-tilt.ts`), pelo qual passa todo gesto de ponteiro, nas duas vistas.
4. **Nenhuma regra lê a vista.** O que a peça conta numa vista ela conta na outra.
5. **Encaixar o mapa de fundo volta para a vista de cima**, porque se faz rente à grade.

## Consequências

- Estado novo da peça pede desenho nas duas vistas.
- O menu da peça sobe por cima da cabeça dela e desfaz a distância, para não encolher no fundo do mapa.
- O navegador compõe mais camadas: num aparelho fraco, arrastar o mapa fica menos liso que no 2D.

## Caminhos não tomados

- **WebGL**: tiraria o desenho do servidor, as camadas de clique e o leitor de tela.
- **O `offsetX` do navegador** para achar a casa: no 3D a conta fica por conta de cada motor, e o erro
  seria silencioso.
- **Guardar a vista na conta**: quem tem celular fraco e monitor bom quer as duas.
