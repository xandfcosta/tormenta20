# 0019 — O parceiro passado mora na ficha de quem o passou, e a do aliado a lê

- **Status:** Aceita
- **Data:** 2026-12-25

## Contexto

Um personagem pode passar um parceiro a outro (p260), e o bônus muda de ficha. Cada
ficha é um agregado, com a própria linha do tempo
([0004](0004-o-estado-do-jogo-se-projeta-dos-fatos.md)). É a primeira vez que o número de
uma ficha depende de um gesto feito em outra.

## Decisão

1. **O empréstimo é fato da ficha de quem passa**, e de mais nenhuma. Ele leva o
   parceiro como estava naquele momento.
2. **A ficha de quem recebe o lê ao ser montada**, pelo `sheet.CampaignContext`, como já
   lê as regras da mesa.
3. **Quem recebeu e dispensa grava na ficha do dono.** A permissão conferida é a da
   ficha de quem recebeu, e só alcança o empréstimo feito a ela.
4. **Quem grava avisa os aliados** cujo empréstimo mudou, para a ficha aberta deles se
   redesenhar.

## Consequências

- O parceiro some das duas fichas no mesmo instante, seja qual for o caminho: chamado de
  volta, a magia que acabou, a cena que fechou.
- A linha do tempo de quem recebeu não conta que o parceiro passou por ali.
- O parceiro que melhora depois de passado só melhora para o aliado quando for passado de
  novo.
- A montaria recebida que volta deixa na ficha do aliado um "montado" que aponta para um
  parceiro que não existe. O motor o ignora, e o próximo Montar o troca.
- A linha não tem chave estrangeira para a ficha do aliado: uma cascata tiraria a linha e
  deixaria o fato.

## Caminhos não tomados

- **Gravar nas duas fichas, na mesma transação**: cada caminho que tira o parceiro da
  ficha do dono teria de lembrar de tirá-lo da outra, e o esquecido deixaria o bônus com o
  aliado.
- **A ficha do aliado montar a do dono para achar o parceiro**: cada ficha montaria outra, e
  duas que se emprestam parceiros se montariam em círculo.
- **Uma lista de empréstimos na campanha**: a magia que acaba na ficha teria de mudar a
  campanha.
