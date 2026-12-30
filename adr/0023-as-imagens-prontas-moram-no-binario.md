# 0023 — As imagens prontas moram no binário, e a silhueta sai do nome da peça

- **Status:** Aceita
- **Data:** 2026-12-30
- **Ver também:** [0021](0021-as-imagens-do-mestre-sao-da-conta.md)

## Contexto

O mestre quer pôr criaturas e objetos no mapa sem procurar imagem para cada um. O app passou a
trazer silhuetas (game-icons.net, CC BY 3.0) e texturas de chão (ambientCG, CC0). O mesmo
goblin aparece no mapa vindo do bestiário, da fila digitada à mão e do rascunho de um lugar, e
só o primeiro tem verbete.

## Decisão

1. **As imagens prontas são arquivos estáticos do binário**, e o catálogo delas é código:
   `domain/library` para as silhuetas, `board.PlaceGrounds` para os chãos.
2. **O tabuleiro cita o id do catálogo**, nunca o endereço.
3. **A peça sem imagem escolhida mostra a silhueta de quem tem o NOME dela**, o que está escrito
   na mesa, e o monograma quando ninguém tem.
4. **O que se escolheu à mão vence o nome**, e a imagem da ficha vence as duas na peça de
   personagem.
5. **A Biblioteca diz os autores e o que mudou nas silhuetas**, como a licença delas pede.

## Consequências

- O app não depende de rede, e o jogador vê a mesma peça que o mestre.
- A criatura que o mestre rebatizou fica com o monograma. A cara não conta quem ela é.
- Renomear uma peça pode trocar a cara dela.
- Um id que sai do catálogo deixa peça sem a imagem escolhida: tirar uma silhueta pede dizer o
  que acontece com quem a usa.
- Só entra no repositório imagem que se pode redistribuir, porque ele é público.

## Caminhos não tomados

- **A silhueta pelo verbete por trás da linha**: entregaria a criatura rebatizada, e a linha
  digitada à mão ficaria sem.
- **Gravar a silhueta na peça quando ela nasce**: as peças que já estão nos tabuleiros
  ficariam sem, e o nome trocado mostraria a cara antiga.
- **As imagens prontas no banco**, como as enviadas: elas não mudam em uso, e viriam numa
  migração a cada imagem nova.
- **Buscar no site delas**: a mesa roda numa rede de casa, às vezes sem internet.
