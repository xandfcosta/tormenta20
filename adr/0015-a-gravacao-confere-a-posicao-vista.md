# 0015 — A gravação confere a posição vista, e o comando que perde decide de novo

- **Status:** Aceita
- **Data:** 2026-12-21

## Contexto

A [0014](0014-a-transacao-so-grava.md) tirou a decisão de dentro da
transação. O comando refaz a dona fora dela, confere, decide, e só então abre a
transação para gravar. Entre o refazer e o gravar não há trava, e dois pedidos
simultâneos decidem sobre a mesma foto.

A 0014 aceitou esse risco por três casos:

- dois lugares com o mesmo nome;
- dois heróis diferentes da mesma pessoa na mesa;
- a campanha passada a outro dono no meio do comando.

Os três gravam um fato na MESMA linha do tempo, a da campanha, e ela é
numerada. Num app de mesa em tempo real, o mestre com duas abas e o jogador
sentando enquanto o mestre mexe são o uso normal, e não uma corrida rara.

## Decisão

1. **O estado refeito carrega a POSIÇÃO VISTA** (`journal.Seen`): até que fato
   da linha do tempo ele já tem. O estado de toda dona a embute, e o `Load` a
   preenche.
2. **A gravação recebe o estado sobre o qual o comando decidiu**
   (`Recorder.Record(ctx, q, decidedOn, fatos...)`). Dentro da transação, que
   já segura a trava de escrita, ela confere a posição vista contra a da linha
   do tempo. Se a linha andou, a decisão foi sobre uma dona que não existe
   mais, e a gravação recusa com `journal.ErrTimelineMoved` sem gravar nada.
3. **O comando que decide fora da transação repete**
   (`journal.RetryWhenTimelineMoved`): ele refaz, decide de novo sobre o que a
   outra aba gravou e grava, por algumas tentativas. Esgotadas as tentativas,
   a recusa é da regra (`app.ErrRefused`), e quem pede tenta de novo. Na
   campanha, a repetição mora num ajudante só (`decideOnCampaign`), que é o
   único caminho por onde o comando recebe a campanha refeita para gravar.
4. **Vale para toda gravação de comando, a ficha também.** Quem não leu a
   dona diz isso: o fato que não depende do que ela tem — a passagem de
   campanhas de quem sai, a migração da ficha, o item novo — se grava pela
   `RecordWithoutReading`, que não confere nada. O que o CHAMADOR decidiu sobre
   a ficha no mesmo comando grava sobre a ficha que o comando guarda.
5. **O comando que decide sobre a dona e não grava fato nela confere do mesmo
   jeito** (`Recorder.ConfirmUnmoved`): apagar a campanha e abrir sessão
   decidem sobre o dono, mas o que escrevem não é fato da linha do tempo.
   Dentro da transação, antes de escrever, eles conferem a posição vista e
   recusam com `journal.ErrTimelineMoved`; a repetição refaz a campanha, e
   quem já não é dono ouve a recusa do dono.

## Consequências

- **Os três riscos da 0014 fecham juntos, e sem índice por caso.** Na segunda
  tentativa, a Cripta repetida acha a da outra aba, o segundo herói ouve "já
  tem personagem nesta campanha", e o comando confere o dono novo.
- **A colisão sem relação também repete.** Um jogador que senta enquanto o
  mestre renomeia faz o rename decidir de novo; ninguém vê nada.
- **Na ficha, a conferência ainda não recusa nada.** A ficha decide DENTRO da
  transação, cuja trava já é dela desde o `BEGIN`, e ali a posição vista é
  sempre a atual. Ela passa a valer sozinha quando a decisão da ficha sair da
  transação, na fatia em que a ficha adotar a 0014, e é lá que a ficha ganha a
  repetição.
- **A conferência só vê a linha do tempo da dona.** A decisão que lê outra
  coisa — a projeção de quem é dono de cada ficha, a lista de membros — está
  coberta quando a mudança dessa outra coisa também grava na mesma linha
  (sentar grava `CharacterSeated`). O que muda fora dela não move a posição.
- **Conferir sem gravar é mais estrito do que o dono pede.** Qualquer fato
  na campanha entre a decisão e a transação — um lugar editado — faz apagar
  ou abrir sessão decidir de novo, e não só a troca de dono. A repetição
  absorve isso sem ninguém ver.
- **Abrir sessão não move a posição da campanha**, porque a sessão não é fato
  dela. A sessão aberta entre a lista e o apagar continua saindo pela cascata
  sem ser esquecida, como a 0014 aceitou.

## Caminhos não tomados

- **Recusar a quem pediu, sem repetir**: mais simples, mas a resposta sairia
  genérica onde a certa é específica ("já existe esse lugar"), e a colisão sem
  relação recusaria o mestre por causa de um jogador sentando. A repetição
  passaria para a mão dele.
- **Conferir só as gravações dos três riscos**: o próximo comando nasceria sem
  conferir e ninguém notaria. Na assinatura, o compilador cobra.
- **A posição num valor ao lado do estado**: seria um segundo parâmetro a
  esquecer, ou a trocar pelo de outra dona. O estado já viaja do decisor até a
  gravação.
- **Um índice ou uma escrita condicional por caso**, como a 0014 fez com a
  cópia do herói: "um herói por pessoa" junta duas tabelas, e nenhum índice o
  diz; e cada caso novo pediria o seu.
- **Escrita condicional para apagar e abrir sessão** (`DELETE ... WHERE
  ownerId = ?`): a regra do dono ficaria escrita duas vezes, no Go e no SQL, e
  a do admin sentado à mesa não cabe numa cláusula.
- **Voltar a ler dentro da transação**: é o que a 0014 recusou, e pelo mesmo
  motivo.
