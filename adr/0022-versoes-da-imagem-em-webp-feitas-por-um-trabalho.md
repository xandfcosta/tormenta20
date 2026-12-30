# 0022 — Tudo se guarda em WebP, e um trabalho do servidor faz as versões menores

- **Status:** Aceita
- **Data:** 2026-12-30
- **Ver também:** [0020](0020-a-imagem-enviada-mora-no-banco.md) e
  [0021](0021-as-imagens-do-mestre-sao-da-conta.md)

## Contexto

O mapa de fundo se guarda com até 4096 pontos de lado, para continuar nítido no zoom máximo.
Num celular, ou na lista das imagens da conta, quase todos esses pontos se jogam fora, depois
de passarem pela rede. E o navegador que não escreve WebP mandava JPEG, que não tem
transparência.

## Decisão

1. **O formato que se guarda é o WebP**, com perda e com transparência. A tela aceita qualquer
   imagem que o navegador abra, e a converte ao reduzir. O que ainda chega em JPEG ou PNG o
   servidor converte antes de dar o id.
2. **Cada imagem de conta ganha versões mais estreitas**, nas larguras do
   `picture.VersionWidths`. Só as menores que a original existem.
3. **Quem as faz é um trabalho do servidor**, fora do pedido: ele acorda quando uma imagem
   entra numa conta, e olha as que faltam ao subir. O que falta mora no banco
   (a tabela `versioned_pictures`), e não na memória.
4. **Quem escolhe a versão é o navegador**, pelo `srcset` e pela largura do mapa na tela.
5. **A versão que ainda não existe leva à original**, sem cache.
6. **A biblioteca é a `github.com/gen2brain/webp`**, a libwebp convertida para Go, atrás do
   pacote `infra/imaging`.

## Consequências

- O mapa aparece assim que o envio termina, e a versão certa entra na visita seguinte.
- O desligamento no meio do trabalho não perde nada: ele recomeça ao subir.
- O servidor passou a abrir imagem. Ele lê o tamanho no cabeçalho e recusa a grande demais
  antes de abri-la, e faz uma por vez, porque cada uma aberta ocupa dezenas de megabytes.
- A imagem que não abre fica marcada como feita e mostra só a original, para não segurar a fila.
- A imagem do personagem não ganha versões: ela já nasce pequena.
- A que foi guardada em JPEG ou PNG antes desta decisão continua como está: o id é o conteúdo,
  e os fatos a citam.
- Mudar as larguras não refaz as imagens antigas: pede uma migração que esvazie a
  `versioned_pictures`.

## Caminhos não tomados

- **O navegador fazer as versões no envio**: o envio cresceria, e uma largura nova não
  alcançaria as imagens já guardadas.
- **Fazer a versão no primeiro pedido dela**: a primeira pessoa a abrir o mapa esperaria, e
  vários aparelhos na mesa pediriam a mesma ao mesmo tempo.
- **O mapa em ladrilhos**, como os mapas de rua: para o tamanho que se guarda, uma imagem
  inteira basta.
- **A libwebp do sistema, por cgo**: pediria um compilador C em cada máquina que constrói o app.
