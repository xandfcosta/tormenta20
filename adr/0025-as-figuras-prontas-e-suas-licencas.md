# 0025 — As figuras prontas dividem o catálogo com as silhuetas, cada uma com a licença dela

- **Status:** Aceita
- **Data:** 2027-01-01
- **Ver também:** [0023](0023-as-imagens-prontas-moram-no-binario.md), [0024](0024-a-altura-do-boneco-e-uma-posicao-na-faixa.md)

## Contexto

As silhuetas dizem o que é a peça, e o dono quer ver a criatura. Duas coleções coloridas podem ser
redistribuídas num app sem fim comercial: o *Dungeon Crawlers*, de Toby Allen (CC BY-NC 4.0), e as
imagens do Battle for Wesnoth, em que cada arquivo diz a licença dele (GPL 2 ou posterior, CC BY-SA
4.0 ou CC0). O que não diz nenhuma segue a do projeto, que é a GPL.

## Decisão

1. **A figura é uma entrada do mesmo catálogo da silhueta** (`library.Entry`), com coleção, autor,
   licença, grupo e pose. O tabuleiro cita as duas pelo id, no mesmo campo.
2. **A figura vence a silhueta de mesmo nome** na peça sem imagem escolhida. Quem escolheu a
   silhueta à mão continua com ela.
3. **A pose é do desenho.** Corpo inteiro fica em pé, com a altura no catálogo; retrato cortado na
   coxa fica na peça redonda; objeto visto de cima fica solto na casa.
4. **O dragão continua silhueta**: a cor do desenho diria de que dragão se trata, e isso é do mestre.
5. **Cada coleção tem a pasta dela**, e o texto da GPL vai junto das imagens que a seguem.
6. **Os arquivos são WebP**, com uma miniatura para a lista em quem é maior que ela.

## Consequências

- Os mapas que já existiam mudaram de cara onde ninguém tinha escolhido imagem.
- **O app não pode ser vendido enquanto trouxer o *Dungeon Crawlers*.** Um uso comercial pede tirar
  a coleção, e as peças que a escolheram voltam à imagem do nome.
- O binário e o repositório crescem com as imagens, e o histórico do git não as esquece.
- Imagem nova entra com autor e licença: sem os dois o catálogo não passa nos testes.

## Caminhos não tomados

- **Um catálogo à parte para as figuras**: a busca, o nome, o abrir e fechar e o crédito seriam os
  mesmos, escritos duas vezes.
- **A figura só quando escolhida à mão**: o mestre teria de escolher o mesmo goblin em cada mesa.
- **Baixar as coleções na instalação**: a mesa roda numa rede de casa, e o endereço de outro site
  some.
- **Os quadros de animação do Wesnoth**: a peça do mapa não se mexe sozinha.
