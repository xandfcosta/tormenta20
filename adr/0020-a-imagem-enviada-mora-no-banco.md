# 0020 — A imagem enviada mora no banco, já recortada, pelo hash do conteúdo

- **Status:** Aceita
- **Data:** 2026-12-30
- **Ver também:** [0021](0021-as-imagens-do-mestre-sao-da-conta.md), a imagem que o mestre envia,
  e [0022](0022-versoes-da-imagem-em-webp-feitas-por-um-trabalho.md), o formato e as versões

## Contexto

O dono de um personagem põe nele uma imagem, que aparece na ficha, na campanha e na peça
do mapa. O app roda numa máquina só, num processo, e o backup é uma cópia do arquivo do
banco. A ficha é a projeção dos fatos dela
([0004](0004-o-estado-do-jogo-se-projeta-dos-fatos.md)), e um fato gravado não muda.

## Decisão

1. **Os bytes moram no banco**, na tabela `pictures`, e se gravam na mesma transação do
   comando que passa a usá-los.
2. **O id é o SHA-256 do conteúdo.** O fato `picture-set` leva só o id. A mesma imagem
   enviada duas vezes é uma linha, e o endereço dela fica em cache para sempre.
3. **Quem recorta e reduz é o navegador.** O servidor recebe um quadrado pequeno, confere
   o formato pelos bytes e recusa o que passa do teto.
4. **Cada ficha tem a sua imagem.** A cópia de campanha nasce com a do rascunho, e trocar
   numa não muda a outra, como o resto da ficha.
5. **A imagem que nenhuma ficha mostra e nenhuma conta guarda sai do banco** no gesto que a
   trocou. Os fatos
   antigos continuam citando o id: eles dizem que houve uma imagem, e nenhuma tela a mostra.

## Consequências

- O backup do banco leva as imagens sem ninguém lembrar delas.
- A foto da câmera não sai do aparelho, nem o lugar onde foi tirada, que vai nos metadados.
- O servidor só confere: até a 0022, ele não abria imagem nenhuma.
- O banco guarda só as imagens em uso. A que saiu existe apenas nos backups anteriores.
- Uma tabela nova que mostre imagem tem de entrar na limpeza. A que faltar é segurada pela
  chave estrangeira: o gesto falha, em vez de sumir com a imagem.
- A referência à imagem é adiada para o fim da transação: a projeção do fato se escreve
  antes dos bytes.
- Quem tem o endereço de uma imagem e uma conta a abre. O endereço não se adivinha, e só
  chega a quem vê a ficha ou a peça.

## Caminhos não tomados

- **Arquivos numa pasta ao lado do banco**: o backup teria duas metades para casar, e o
  comando que falha deixaria um arquivo órfão.
- **Guardar o original e recortar no servidor**: pede uma biblioteca de imagem no processo
  e guarda a foto inteira para mostrar um quadrado dela.
- **Trocar a imagem em todas as cópias do personagem**: o jogador pode querer uma cara em
  cada campanha.
- **Uma limpeza de tempos em tempos**: pede um agendador para o que o próprio gesto já sabe.
- **Os bytes dentro do fato**: cada troca de imagem engordaria a linha do tempo, que se lê
  inteira para refazer a ficha.
