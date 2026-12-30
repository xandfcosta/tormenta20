# 0021 — As imagens que o mestre envia são da conta dele, e o tabuleiro cita o id

- **Status:** Aceita
- **Data:** 2026-12-30

## Contexto

O mestre põe um mapa de fundo no tabuleiro e no rascunho de lugar. O mesmo mapa serve a
mais de um lugar e a mais de uma campanha dele. A imagem do personagem
([0020](0020-a-imagem-enviada-mora-no-banco.md)) é diferente: ela é de uma ficha só, e sai
do banco quando a ficha a troca.

## Decisão

1. **A imagem enviada pelo mestre entra na conta dele**, na tabela `account_pictures`, com o
   nome do arquivo. Ela vale em todas as campanhas dele, e outro mestre não a vê na lista.
2. **O tabuleiro e o lugar citam só o id**, dentro do estado em JSON, com o encaixe na grade.
3. **Tirar o mapa do tabuleiro não o tira da conta.** A limpeza das imagens que ninguém usa
   conta as da conta como usadas.
4. **O pedido que cita uma imagem já enviada confere que ela é da conta** de quem pede.
5. **O mapa tem um teto próprio**, maior que o do recorte do personagem. Quem reduz continua
   sendo o navegador.

## Consequências

- Reusar um mapa não envia nem grava os bytes de novo.
- O estado do tabuleiro, que cada fato guarda, continua pequeno: leva um id e quatro números.
- O banco cresce com o que o mestre envia, e só encolhe quando ele tira da conta.
- O id dentro do JSON não tem chave estrangeira. Quem tirar uma imagem da conta tem de dizer
  antes o que acontece com os tabuleiros que a mostram: o banco não segura.
- Apagar a imagem avisa onde ela está em uso, e o segundo toque a tira também desses
  tabuleiros e lugares. Recusar enquanto houver uso obrigaria o mestre a caçar cada um; deixar
  o mapa órfão mostraria uma imagem quebrada.
- O jogador recebe o endereço do mapa só no tabuleiro que ele vê. Com a cortina fechada, o
  estado inteiro não chega a ele.

## Caminhos não tomados

- **A imagem da campanha**: o mestre enviaria o mesmo mapa em cada campanha.
- **A imagem do lugar, apagada com ele**: tirar o mapa por engano pediria o arquivo de novo,
  e o tabuleiro aberto do zero não tem lugar.
- **Uma tabela que liga tabuleiro e imagem**: daria a chave estrangeira, e seria uma segunda
  escrita do que o fato do tabuleiro já diz, com o rascunho e a cópia da campanha para manter.
