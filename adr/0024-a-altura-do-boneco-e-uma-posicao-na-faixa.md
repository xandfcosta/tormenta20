# 0024 — A altura do boneco é uma posição na faixa do tamanho, e mora com a imagem

- **Status:** Aceita
- **Data:** 2027-01-01
- **Ver também:** [0020](0020-a-imagem-enviada-mora-no-banco.md), [0021](0021-as-imagens-do-mestre-sao-da-conta.md)

## Contexto

Uma imagem recortada pode ficar em pé no mapa, sem o disco da peça. Recortes de origens
diferentes têm escalas diferentes: sem uma medida, o anão sai do tamanho do ogro. O livro dá o
espaço de cada tamanho (Tab. 1-21, p107), e não uma faixa de altura.

## Decisão

1. **As faixas de altura são decisão da mesa**, uma por tamanho, em `engine.HeightRangeForSize`.
   Nenhuma regra as lê: a altura é só desenho.
2. **Guarda-se a posição na faixa, de 0 a 1**, e não os metros. Quem muda de tamanho continua
   alto ou baixo para o novo.
3. **A pessoa acerta a altura no envio**, ao lado de uma pessoa comum. O app não procura a cabeça
   dentro da imagem.
4. **No mapa 2D todos encolhem na mesma proporção** (`engine.DollScale`), para o mais alto de
   todos caber no espaço dele.
5. **A borda e a altura moram com a imagem.** A do personagem é um fato da ficha, com uma imagem
   só da peça, separada da imagem da ficha. A do mestre é da imagem da conta, e vale para toda
   peça que a mostra.
6. **A imagem com fundo é avisada, e não recusada.**

## Consequências

- Trocar a imagem de uma peça do mestre troca a altura junto, e o tabuleiro continua citando só
  o id.
- Mudar a borda de uma imagem da conta muda mesas que não ganham fato nenhum. Quem as acorda é o
  `library.Shelf`.
- O mestre não tem duas alturas da mesma imagem. Quem precisar delas envia a imagem duas vezes.
- Um Minúsculo em pé fica pequeno no mapa afastado. O alvo do toque continua sendo a casa.

## Caminhos não tomados

- **A altura em metros**: uma forma selvagem ou um efeito de tamanho pediria outro número.
- **A altura na peça**: o mestre a acertaria de novo em cada goblin.
- **Um multiplicador livre**: deixaria a peça desenhada de um tamanho que as regras não lhe dão.
