# 0014 — A transação só grava: conferir, validar e decidir vêm antes dela

- **Status:** Aceita; o risco de decidir sobre estado velho foi fechado pela [0015](0015-a-gravacao-confere-a-posicao-vista.md)
- **Data:** 2026-12-19

## Contexto

O item 3 do [0002](0002-comando-numa-transacao-publica-evento-depois-do-commit.md)
mandava ler DENTRO da transação tudo o que decide: a checagem de dono, a de
unicidade, o estado refeito. A transação abre com `_txlock=immediate`, então ela
pega a trava de escrita do SQLite no `BEGIN`, e todo outro escritor espera. Tudo
o que se lia lá dentro — a campanha refeita da linha do tempo, a ficha de cada
membro, a lista de itens — segurava a trava pelo tempo da leitura.

A decisão do dono foi outra: validação antes da transação, e a transação aberta
no momento em que se vai mutar dados.

## Decisão

1. **A ordem de um comando é: a trava, a validação, a decisão, e só então a
   transação.** A trava é a do dono (`session.Access`). A validação é o
   rascunho torto. A decisão sai do estado refeito (`journal.Recorder.Load`) e
   da projeção. Tudo isso é lido antes do `BEGIN`, pelo pool de leitura.
2. **A transação só grava**: o fato, a projeção dele, o id novo e o carimbo.
   Ela não relê o que já foi decidido. O que mora no registro faz parte da
   gravação: o `Record` conta a posição da linha do tempo, e o `NextID` lê o
   maior id.
3. **A corrida que importa se fecha NA ESCRITA**, e não numa releitura:
   - por restrição do banco, como o índice único da cópia do herói, que vira
     "já está na mesa";
   - ou por escrita condicional, que devolve as linhas afetadas, como o uso do
     convite que só se grava pelo convite aberto e o gasto do link de
     redefinição.

   Zero linhas, ou a violação da restrição, é a recusa, e ela desfaz o comando.
4. **A regra e a melhoria da mesa são passos da CONTA, e não escrita na
   ficha.** Elas mudam o mundo da campanha, e não precisam reescrever ficha
   nenhuma:
   - o poder concedido que a regra deixou de emprestar fica guardado na ficha
     e para de somar, porque o motor só soma o concedido que a ficha pode ter
     agora;
   - a melhoria apagada continua no item e soma zero.

   O comando grava o fato da campanha e carimba as fichas da mesa, e a ficha
   recalculada diz o resto.

O guarda é o `TestNoCampaignOrAccountCommandReadsInsideItsTransaction`. Ele
acusa, dentro de um `GestureTx.Do` de `app/campaign` e `app/accounts`, a trava,
o estado refeito, o SELECT do sqlc e o SQL cru que lê. Ele segue os ajudantes do
mesmo pacote. Na ficha, o irmão dele, o `TestNoSheetCommandReadsInsideItsTransaction`,
mede os comandos que já são caso de uso (`character.Commands`, ADR 0017).

## Consequências

- **Decidir sobre estado velho** era o risco aceito aqui: dois pedidos
  simultâneos decidem sobre o mesmo estado. A gravação que confere a posição
  vista, e o comando que perde e decide de novo, o fecharam
  ([0015](0015-a-gravacao-confere-a-posicao-vista.md)). Onde a corrida não
  passa por uma linha do tempo, ela se fecha na escrita (item 3), e não
  voltando a ler dentro da transação.
- **A regra que volta devolve o poder.** Desligar e religar a regra traz o
  poder escolhido de volta, sem o jogador escolher de novo.
- **A ficha antiga deixa de somar o poder de outro deus.** Esse é o poder que
  ela ainda guarda de antes de a troca de deus tirá-lo. Ele continua guardado,
  e o passo da devoção o mostra como "de outro deus" para sair.
- A lista do item guarda o id da melhoria apagada até o jogador gravar o item
  de novo. A tela só oferece as que existem, então ela sai nessa gravação.
- Cada parte que ainda lê dentro da transação adota esta regra na fatia dela, e
  então entra no guarda (`TestNoSessionGestureReadsInsideItsTransaction` e os
  irmãos), que nomeia o que falta.

## Caminhos não tomados

- **Reler dentro da transação** (o item 3 do 0002): segura a trava de escrita
  pelo tempo da leitura, e cada comando paga por isso mesmo sem corrida.
- **Duas transações para a regra da mesa**: gravar a regra, e numa segunda tirar
  o poder da ficha. Uma falha entre as duas deixaria o poder na ficha, e a
  segunda precisaria da foto do "antes", que um evento que só acorda não
  carrega.
- **O evento carregando o "antes"**: o evento só acorda (0002), e a fila do
  barramento descarta evento quando enche.
- **Um fato de diferença na ficha para tirar a melhoria do item**: resolve a
  escrita sem ler a lista, mas cria um fato que só existiria para limpar o que
  já não soma.
