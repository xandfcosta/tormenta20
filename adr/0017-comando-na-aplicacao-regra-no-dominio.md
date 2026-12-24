# 0017 — O comando é o caso de uso, na camada de aplicação, e a regra mora no domínio, sem banco

- **Status:** Aceita
- **Data:** 2026-12-22

## Contexto

Os ADRs 0002, 0014 e 0015 dizem como um comando roda: numa transação que só
grava, sobre o estado refeito, conferindo a posição que viu. Nenhum diz QUEM é
o comando, e a ficha mostrou o preço disso.

A ficha tem uma borda, o `sheetCommand` (que não existe mais: saiu quando o
último gesto da ficha virou comando), que abre a transação em volta da rota
inteira. A rota chama quantos métodos do `character.Plays` quiser, e tudo cai
num commit. Quem desenha o caso de uso é a tela:

- em cerca de metade das rotas, a tela refaz a ficha, calcula e passa ao
  `Plays` a decisão já tomada (o nível que desce, a diferença das escolhas, a
  regra inteira do poder concedido);
- métodos do `Plays` chamam outros métodos do `Plays`, e a tela compõe vários;
- a regra que grava mora no `domain/sheet`, o único pacote do `domain/` que
  toca o banco: ele refaz a ficha, lê consultas e grava o fato.

Com a regra presa ao banco, o comando não consegue decidir antes da
transação: cada gravador do domínio refaz a ficha lá dentro.

## Decisão

**Duas camadas.**

- **Aplicação (`app/`): o comando é o caso de uso.** A tela chama UM comando
  por gesto. Ele confere quem pede, lê, valida, decide e grava, e é ele quem
  abre a transação. Comando não chama comando.
- **Domínio (`domain/`): a regra.** Ela recebe o estado refeito e o pedido, e
  devolve a recusa ou os fatos, sem banco. Vários comandos usam a mesma regra.

**Na ficha, a regra decide sobre uma `sheet.Decision`**: a ficha refeita e os
fatos que o comando já decidiu, com uma cópia da ficha que segue cada fato, para
o passo seguinte decidir sobre o que o anterior decidiu. O comando refaz a
ficha pelo pool de leitura, entrega a decisão às regras, e grava tudo de uma vez
(`sheet.RecordDecision`) numa transação. Se a ficha andou desde que foi refeita,
a gravação recusa e o comando decide de novo, como o `decideOnCampaign`.

**A regra com um dado no meio se divide em conferir, rolar e gravar.** O dado
é da aplicação (ele vai à faixa da mesa), e o domínio não o conhece. Então o
domínio confere sem escrever (`sheet.CastAskedOf`, `sheet.UseAskedOf`), o
comando rola, e um método da decisão grava com o rolado
(`Decision.SpendTheCast`, `Decision.SpendTheUse`). A ordem fica a do livro: a
recusa vem antes do dado, e o total da mesa que os dados não tiram é recusado
sem gastar nada. Um método só que recebesse a rolagem como função faria o
domínio chamar a aplicação.

**O comando avisa que mudou, depois do commit** (ADR 0002), e não a borda da
tela: o próximo chamador dele — a bancada, a Mesa — grava e avisa sem lembrar
disso. O que ele precisa para conferir quem pede é uma leitura do mesmo
assunto (`character.Reads`), e a tela pergunta a ela, para a regra de quem
alcança a ficha ter uma resposta só.

**O que atravessa assuntos é regra, não comando.** O gesto da ficha que custa
uma ação da vez orquestra a regra da vez da sessão; ele não chama o comando da
sessão.

## Consequências

- A tela deixa de decidir: a rota lê o pedido, chama o comando e desenha o que
  ele respondeu, ou a recusa.
- A regra se testa sem banco, e a mesma regra serve à ficha, à Mesa e ao
  descanso.
- O id que nasce de uma decisão se cunha na gravação, que é onde há transação
  (ADR 0016). Até lá, a linha nova leva um id da decisão, para o passo
  seguinte a achar na cópia, e a gravação o troca pelo da tabela, que a
  decisão gravada responde ao comando que o devolve.
- **Onde o código ainda não segue:**
  - o `Plays`, que ainda grava decidindo dentro da transação: a troca da lista
    de condições pela API, a subida e a semente;
  - o `domain/sheet` ainda tem banco: cada regra que já decide sobre a
    `Decision` mantém, ao lado, o gravador antigo (`decideAndRecord`) para quem
    ainda não migrou, e o registro da linha do tempo da ficha ainda mora nele.

  Cada família de rotas da ficha migra numa fatia. Quando a última migrar, o
  registro sai do `domain/` e o guarda de "domínio sem banco" passa a valer para
  ele inteiro, AO PÉ DA LETRA, como o do `domain/board`: nenhum pacote do
  domínio importa o `sqlcgen` nem o `infra/`. As linhas do banco que o
  `domain/sheet` usa como dado viram tipos do domínio, e a projeção dos fatos
  (`db.RowChange`) sai dele.

## Caminhos não tomados

- **Emprestar a ficha refeita à transação**: o comando refaria a ficha fora e a
  deixaria guardada na transação, e os gravadores do domínio a achariam pronta.
  A mudança seria pequena, mas a decisão continuaria no gravador do domínio, e
  um gravador novo que relesse a ficha voltaria a ler dentro da transação sem
  ninguém perceber.
- **Gravar a cada passo da regra**: a transação aberta no primeiro passo
  seguraria a trava de escrita pelo tempo de todas as decisões seguintes.
- **Comando que chama comando**: cada um abriria e confereria por conta
  própria, e o que um gesto grava deixaria de ser um caso de uso só.
- **Uma camada só**: a regra que vive dentro do comando não se reusa, e cada
  comando acaba escrevendo a sua cópia dela.
