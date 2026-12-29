# O motor de regras

O ECS do motor, os modificadores, o dano, o deslocamento, o golpe e a manobra. Faz parte do [guia do engine](../CLAUDE.md).

## A regra de EMPILHAMENTO mora onde o `targetKey` mora

O `TestNoEntityStacksWithItself` (`domain/engine/modifier_stacking_rules_test.go`)
prende a p226 — uma entidade não declara dois modificadores não-condicionais no
mesmo alvo e tipo — com o balde do `targetKey` real, lido no `Modifier` real
(passando pelo `UnmarshalJSON`). **Guarda que precisa de regra privada do motor
mora no motor**: `switch` espelhado noutro pacote diverge em silêncio.

**Quem disputa com quem se diz no BALDE da parcela** (`Contribution.stackBucket`),
e as duas pilhas o leem: a do mundo (`resolveStacking`), que cala o termo que
perde, e a das parcelas (`resolveStack`), que junta as pilhas das perícias com
a resistência. O balde é o tipo de bônus; vazio no `untyped`, que soma
sempre; e com o item no modificador que aumenta o bônus do próprio item
(`Modifier.RaisesItem`: a Reforçada, o Defensor, o Guardião). Assim a Reforçada
da armadura e a do escudo somam, e o Defensor e o Guardião no mesmo escudo
disputam. O termo vira parcela por uma função só (`contributionOf`), e é por ela
que o mundo pergunta o balde.

## A MANOBRA é o primeiro teste OPOSTO do motor

O resto do combate mede um total contra um número parado; na manobra (p234) os
DOIS lados rolam, e o `ResolveManeuver` recebe dois `d20`. Duas regras da
página:

1. **a MARGEM viaja**, porque é regra — cinco ou mais dão efeito extra ao
   derrubar e ao desarmar, e o empurrar ganha 1,5m por cada 5;
2. **o defensor sempre rola LUTA**, mesmo com arma de disparo: a proibição de
   ataque à distância é de quem ATACA.

**A manobra divide o provisório com o golpe**: ela É ataque corpo a corpo, e
dois provisórios seriam duas verdades sobre a cena. `proposesAttack` e
`proposesManeuver` delegam ao mesmo `proposeStrike`: as conferências antes da
rolagem são as mesmas. **O BÔNUS conhece o LADO**: o `Desejo de Liberdade`
ajuda quem é agarrado, não quem agarra; o escopo está na chave do `targetKey`,
e um caso prende os dois lados.

## O GOLPE EM DOIS TEMPOS: o dano só existe depois da decisão do mestre

O crítico muda QUANTOS dados se rolam (p231), e quem diz se houve crítico é o
mestre ("O veredito é do mestre", no [CLAUDE.md da raiz](../../CLAUDE.md)). Rolado
junto do d20, o dano sairia multiplicado pela SUGESTÃO do livro, e quem rola na
mão não saberia quantos dados pegar.

- **O teste**: o `JudgeAttack` devolve a rolagem, a Defesa e a sugestão
  (`Hit`, `Critical`), sem dano. O provisório leva a margem e o multiplicador da
  ARMA (`CritRange`, `CritMult`), que o botão "Crítico ×N" escreve.
- **A decisão** (`Ruling`: `miss`, `hit`, `critical`) é do mestre, UMA vez
  (`live.RuleAttack`). No acerto e no crítico ela já guarda o que rolar
  (`DamageToRoll`, do `engine.DamageToRoll`), na ordem em que os dados se leem:
  a arma primeiro, os extras depois. Quando a carta tem **linhas do dano**
  (`WeaponCard.DamageVariants`: a Arma Improvisada e a Chave, p76), ela guarda uma
  fórmula por linha, o normal marcado; quem atacou escolhe a linha
  (`live.ChooseDamageLine`) antes de rolar, e o "Rolar" e o "rolei na mão" seguem
  a escolhida — é assim que o sistema sabe a situação, sem interruptor.
- **O dano** é de quem atacou, ou do mestre por ele (`live.AttackAwaitingDamage`):
  o `RollAttackDamage` troca a sugestão pela decisão (`applyTheRuling`) e rola.
  Na mão, o `DiceRolledByHand` entrega os dados na mesma ordem, confere cada um
  contra as faces e o caso de uso recusa os que sobram.
- **O ✓ exige decisão e dano** (`AttackToCommit`). A manobra não tem ✓: a
  decisão dela é **Sucesso** ou **Falha** (`success`, `failure`,
  `live.RuleManeuver`), e ela se encerra ali, porque não rola dano. A Falha
  mantém a ação gasta, como o erro.
- **O erro ENCERRA o golpe**: a ação e o PM pagos na proposta ficam pagos, e ele
  deixa o que o ✓ deixaria — guarda da investida, gatilhos cumulativos
  (`leavesAfterTheStrike`).
- **O ataque encerrado fica para ser lido** (`PendingAttack.Settled`): o erro do
  golpe e a manobra decidida continuam na carta de quem atacou, com "o mestre
  disse: errou" (ou Sucesso, ou Falha) e um Fechar, até a vez mudar
  (`dropTheSettledAttack`), o próximo ataque o substituir ou quem atacou o fechar.
  Encerrado, ele não trava o próximo ataque, e a carta do mestre sai.
- **Rolar de novo vale antes da decisão** (p226): o `Reroll` recusa depois dela.
- **Os campos da mão são sinais NUMERADOS** (`damage_die_1`…), montados em Go
  (`handDamageSignal`) e declarados vazios a cada cartão
  (`handSignalsDeclaration`), para o dado de um ataque não vazar para o
  seguinte. Um campo vazio recusa o gesto: misturar o dado da mesa com o do
  servidor seria pior que pedir o que falta.

- **Na mesa do JOGADOR o cartão FLUTUA** no desktop e se arrasta pela cabeça
  (`lib/float-card.ts`, `data-float` e `data-float-handle`); no celular fica no
  fluxo e mostra SÓ A CABEÇA, e o corpo é o diálogo `attack-sheet` que ela abre.
  É o mesmo nó nas duas larguras: no desktop o diálogo é desenhado dentro do
  cartão (`display: contents`), para o conteúdo não existir duas vezes. Ele nasce
  embaixo, à direita, e a posição vive no `style`, que o remendo do servidor
  apaga; o observador do `float-card.ts` a devolve a cada remendo, antes da
  pintura. O `attack-card-float.spec.ts` prova com um remendo que muda o PRÓPRIO
  cartão — passar a vez não o remenda, e "ficou no lugar" mediria o nada.
- **Na mesa do MESTRE ele é um pedido das notificações** (ver GLOSSARY,
  **notificações**, **pedido** e **sino**), com o movimento proposto, o teste de
  quem sangra, o Estandarte e o Marcar. Cada pedido é uma região do fluxo dentro
  de um INVÓLUCRO que não é região (`gmRequestSlot`): o `lib/gm-inbox.ts` escreve
  nele o que é do aparelho — o aviso à vista, o item aberto —, e o remendo, que
  reescreve os atributos da região, não alcança o que está em volta. O aviso
  nasce quando a `data-request-key` muda, então a chave diz o que o pedido PERGUNTA:
  julgar e confirmar o mesmo golpe são duas, e mais uma parada no mesmo movimento
  é a mesma. O que o sino conta é do servidor (`requestsWaiting`), e o resto é do
  navegador, no `gm-inbox.spec.ts`.
- **No celular não há notificações**: a caixa e os invólucros são
  `display: contents`, e cada pedido fica no fluxo da mesa. O do movimento
  (`move-sheet`) pousa sobre o pé do mapa sem altura própria, para o mapa não
  encolher debaixo do dedo que soltou a peça, e a cabeça traz o Confirmar à mão.
  O `board-cards-mobile.spec.ts` mede as duas cabeças.
- **O pedido mora FORA do mapa**: dentro dele, cada aliado tocado no Estandarte
  remendaria o mapa debaixo do dedo de quem arrasta.

**A dose da Injeção alquímica sai na decisão** (p165): o provisório leva a dose desde o
d20, e o `session.Store.RuleAttack` a tira da arma no acerto e no crítico, na mesma
transação da mesa. Cancelar o ataque antes do ✓ a devolve. Ela não entra
nas parcelas do dano: o efeito é uma frase na faixa, e quem aplica é o mestre. Carregar é
recusado enquanto o ataque de quem carrega não acabou (`live.HoldsTheCharacter`), e é isso
que impede a dose devolvida de encontrar a arma cheia.

**A proposta é imutável** (decisão do dono). O `engine.FreezeStrike` guarda nela a arma, o
alvo e a Tabela 5-3 do instante do d20, e a decisão, o dano e o rolar de novo leem dali, e não
da ficha: ligar uma postura depois de propor não muda o golpe. O próximo ataque só existe
depois da resposta do mestre (`live.RefusesANewAttack`): o erro, o ✓ ou o cancelamento dele. O
jogador não retira a proposta, porque isso seria um d20 novo de graça. Ela aceita duas trocas, e
nas duas só o dado muda: o "rolar de novo" pago do d20 (p226), antes da decisão, e o Destruidor
(p41, p65), depois do dano rolado e antes do ✓ — os 1 e 2 dos dados DA ARMA de uma vez, uma vez
só (`LowWeaponDice`, `RerollLowWeaponDice`). O dano é refeito inteiro a partir do golpe congelado,
com os dados novos da arma e os extras como saíram (`combat.Strike.RerollLowDamage`).

**O congelar também tira o dado que o alcance não alcança.** Com o tabuleiro medindo o alvo além do
alcance curto, 9m de corpo a corpo (`TargetBeyondShortRange`), o golpe à distância perde o dado que só
vale em alcance curto (`ExtraDamage.Range`, o +1d8 da Escaramuça, p51): o dano a rolar e o rolado leem a
carta congelada, e nenhum dos dois o vê. A conta diz "além do alcance curto", e só quando a linha tirou
alguma coisa.

**A proposta paga ao nascer** (decisão do dono, `session.Store.ProposeAttack`): a ação e o PM do
impulso saem ali, na mesma transação, e o PV que o gasto da Tumular cobra também (rolado na
proposta, `PendingAttack.BoostHitPoints`). Assim a postura que não couber é recusada na hora dela, e
a resposta do mestre não falha por um gesto posterior. O gasto de encanto é uma vez por rodada de
quem ataca (`Scene.OncePerRoundUsed`, que sai quando a vez dessa linha recomeça), conferido antes
da ação. O da Anticriatura vale contra o tipo escolhido no encanto, e a proposta guarda o tipo e o que
a mesa sabia do alvo no instante do d20 (`PendingAttack.BoostAgainst`): o tipo do bestiário e do bloco
do mestre, e a raça do personagem. Quem lê é o `book.TargetOfTheChosenKind`, e só a faixa do mestre o
escreve.

**O disparo do encanto não é proposta** (a bola de fogo da Flamejante, p335): ele troca o golpe e não
tem d20 nem decisão. O motor o devolve em `EnchantBlasts`, fora das ofertas da linha de ataque, e o
`session.Store.FireBlast` cobra numa transação a vez da rodada do encanto (o mesmo `EnchantBoostID`),
a ação padrão de quem está na vez e o PM, e guarda o disparo em `LastBlast`. Ele não tem
cancelamento: aconteceu, e o mestre aplica o dano e a resistência. O cancelamento do mestre devolve a ação
(só ao turno de onde ela saiu), o PM do impulso e dos "rolar de novo" (cada ponto de onde saiu,
ao poço ou à poça temporária, pelo `sheet.PoolReceipt`), o PV do gasto (pelo mesmo recibo: o que a
poça temporária pagou volta para ela), a vez da rodada do encanto e a dose. Reiniciar o combate com a proposta sem resposta devolve do mesmo jeito. O erro
aconteceu, e fechar a leitura dele não devolve nada. O "rolar de novo" é conferido e pago na
transação que troca o dado (`session.Store.RerollAttack`).

**Os gatilhos cumulativos leem a postura da proposta** (`AttackerStances`, `TargetStances`),
dos dois lados, porque ela é um retrato do personagem: ligar a Fúria depois do crítico não sobe
o bônus, e encerrá-la antes do ✓ não tira (`sheet.CumulativesInTheAir`). Gravado com a postura já
encerrada, o bônus fica até a cena acabar, ou até a próxima fúria acabar.

**As armas naturais têm carta própria**, depois do desarmado (`naturalCards`), e o catálogo as
declara em `NaturalWeapon`. O ataque extra delas (p25) abre com a resposta do mestre ao golpe da
ação agredir, a manobra inclusive: a investida não é agredir, e a arma natural do golpe não é
"outra arma" para ela mesma, mas abre as outras. Ele é outra proposta, que não gasta ação e paga o
PM da fonte uma vez por vez (`live.TakeExtraStrike`).

**O que a decisão do mestre abre mora num lugar só** (`live.WhatTheRulingOpens`, ALE-659): o erro do golpe,
o ✓ do acerto e o Sucesso ou a Falha da manobra chamam a mesma função, que lê a decisão gravada na proposta.
O ataque extra abre com qualquer resposta a agredir; a manobra em seguida, com a decisão que o verbete dela
pede. Nada que dependa de um desfecho é rolado antes dele.

**O ataque pago dos poderes também** (`paid_extra_strike.go`, ALE-651): o Ataque Extra e o Golpe
Relâmpago declaram o preço no verbete (`ClassPower.ExtraStrike`), a carta os leva em `PaidExtras`, e a
trava da mesa conta pela fonte, que é o poder. O Golpe Relâmpago só sai depois de agredir desarmado — a
cena guarda isso em `ExtraOpenedUnarmed`, que o "voltar a vez" devolve junto do resto do extra.

**A manobra em seguida é a irmã dele** (`follow_up_maneuver.go`, ALE-651, ALE-659): o Lutador de Chão e a
Mão na Boca declaram no verbete (`ClassPower.FollowUp`) a manobra livre, o gesto que vem antes, a decisão
dele que a abre (`On`: o acerto do golpe, o Sucesso da manobra) e o interruptor que o gesto pede. O gesto
rolado a ARMA na proposta (`PendingAttack.FollowUps`) — é ali que o Ataque Furtivo ligado é conferido —, e a
decisão a abre na cena (`Scene.FollowUpOpen`). A manobra que a faz sai sem gastar ação, contra o mesmo alvo,
pelo PM do poder (`live.TakeFollowUp`). O cancelamento a devolve aberta, e o "voltar a vez" também.

**O ataque adicional dos estilos usa o mesmo caminho** (`offerStyleStrikes`, p125). Ele é uma
**declaração**: o Usar do poder liga a flag dele (`book.DeclaredFlag`), o -2 vale nos dois ataques, e
por isso o golpe só abre o segundo se já saiu com ela ligada. A flag se desliga sozinha quando a vez
volta (o `Ends: own-turn` do modificador) e no fim da cena; o "encerrar" da aba Efeitos desfaz o uso
por engano. As Duas Armas e a Ambidestria de classe pedem a outra arma empunhada ou a outra ponta da
arma dupla, e o Disparo Rápido, a mesma, com o primeiro golpe pagando a ação completa. A falta da arma
leve e a arma que não é arco só ganham aviso no Usar: quem decide é o mestre. A Forma Ágil (p63) é a
declaração sem poder próprio (`book.Declaration`): o gesto é o do card da Forma Selvagem, o -2 mora no
poder da Forma Selvagem, e as duas armas naturais, iguais, são uma carta que abre o adicional nela
mesma (`agileShapeStrike`). Só a Forma Ágil a oferece, e quem confere é o `OffersTheDeclaration`.

A ordem e quem faz cada passo estão presas no `TestTheDamageIsRolledOnlyAfterTheGMRules`
e no `TestTheGMsMissEndsTheAttackWithoutDamage`; a regra de dano sobre a
decisão, no `attack_ruling_rules_test.go`. Os casos de regra do livro decidem
como ele sugere (`suggestedAttack`), porque é assim que os exemplos se escrevem.

## A MANOBRA ANUNCIA a condição e o desfecho ao mestre; ela não os aplica

Duas das cinco manobras deixam condição — *"você deixa o alvo CAÍDO"* e *"uma
criatura AGARRADA fica desprevenida e imóvel"* (p234). As outras três têm efeito
de ITEM ou de MOVIMENTO, e condição ali seria inventar regra.

**O resultado guardado não traz vencedor nem aplica nada:** o `ManeuverOutcome`
tem os dois totais, a `Margin` e o `ConditionOnAWin`, a condição que o livro
RESERVA à vitória. Quem marca condição é o mestre, pelo `toggleCondition` da
fila.

**A LEITURA do embate é só para o mestre** ("O veredito é do mestre, e só ele o
vê", no [CLAUDE.md da raiz](../../CLAUDE.md)). O `engine.ReadManeuver` aplica o
desempate da p234 — maior total; no empate, maior bônus; bônus iguais, outro
teste —, e a faixa do mestre diz sucesso, falha ou empate, e o efeito extra da
margem de 5. A faixa do jogador passa pelo `forPlayer`, que tira o veredito, a
Defesa e o lado de quem resiste. Ele parte do cartão INTEIRO e apaga o que é só
do mestre, e o `TestEveryAttackCardFieldSaysWhoSeesIt` exige que todo campo do
cartão diga quem o vê: campo novo reprova até alguém decidir.

- O `TestTheManeuverNeverDeclaresAWinner` varre os campos do `ManeuverOutcome`
  por reflexão: o vencedor não é guardado nem aplicado.
- O `TestNoManeuverTextTheTablePlayerSeesDeclaresAWinner` varre o TEXTO da
  faixa do JOGADOR atrás de palavra de desfecho, que compila.
- O `TestOnlyTheGMSeesTheAttackVerdict` desenha a mesma mesa para os dois
  papéis, que é o predicado.
- **O id não vai para a tela**: o `book.ConditionName` o traduz (regra do
  `GLOSSARY.md`: id em inglês no código, texto em português na tela).

## Todo ALVO de modificador é declarado, e o RÓTULO não conta como leitor

Cada alvo do `targetKey` está numa das listas do
`domain/engine/modifier_target_rules_test.go`: os que o motor APLICA, com o
arquivo que os lê (e o teste confere que ele lê mesmo); os INERTES por decisão
(`targetsDeclaredInert`), com o motivo; e os que ninguém aplica AINDA
(`targetsNobodyAppliesYet`), que são defeito aberto. Elas cobrem exatamente o
`switch`, nos dois sentidos, e reprovam pelo nome. **As duas últimas só podem
encolher.** **O rótulo do
`serve/web/sheetui/effects_labels.go` NÃO conta como leitor**: o defeito caçado
é o modificador que aparece na aba Efeitos sem entrar em conta nenhuma.

Três famílias de inércia, três consertos:

- **o mecanismo ESQUECEU** (havia conta e ela não olhava o modificador): uma
  linha, e o teste nasce vermelho;
- **o mecanismo NÃO EXISTE**: construir o gesto, ou declarar por escrito que
  não será construído, como o `tempMp` (o app não modela PM temporário);
- **o alvo não devia existir** (só lendo o livro): era outro alvo, já existente,
  com condição; reescreva a entrada do catálogo.

**Casar nome não é casar conceito**: o nome de um alvo num arquivo do motor pode
ser outra coisa com a mesma grafia.

## O motor usa ECS onde a consulta ATRAVESSA entidades

**ECS ONDE SE PAGA; função onde há uma entidade só** (decisão do dono, que
trocou o critério de "aprender ECS"). A pergunta que decide é *"esta regra
compõe o que VÁRIAS entidades concedem, ocupam ou sofrem?"*. Se compõe, ela é
ECS: quem é a ENTIDADE, que COMPONENTES ela carrega, e que SISTEMA os lê. Se a
pergunta tem uma entidade só, é função em linha reta — a assinatura é o
escalonador, e o compilador cobra a ordem que, em sistemas, só um guarda
cobraria. **Quem escolhe ECS paga o guarda de denominador junto**, um irmão do
`TestEveryAttackSystemWritesItsComponent` com a lista à mão.

O pipeline da ficha é coleta → resolução → derivação → decomposição; o ataque é
um mundo à parte. Onde é ECS, a entidade muda porque a pergunta muda:

| fase | entidade | pergunta |
|---|---|---|
| **coleta** (`collect_ecs.go`) | a FONTE | quem concede alguma coisa a este personagem? |
| **resolução** (`resolve_ecs.go`) | o TERMO | quanto vale `defense`, e por quê? |
| derivação (`derive_sheet.go`) | — função: a ficha é uma só | qual é o número final? |
| **ataque** (`attack_ecs.go`) | a PARCELA DE DANO | de que se soma este dano, e o que ficou de fora? |
| **situação especial** (`special_situations_ecs.go`) | a LINHA da Tabela 5-3 | o que a cena em volta faz com este ataque? |
| **ocupação do plano** (`board_occupancy_ecs.go`) | a PEÇA | que quadrado está tomado, e quem já tem peça na mesa? |
| **terreno sob a peça** (`situations_ecs.go`) | a PEÇA | que terreno ela está pisando, e o que ele faz com o ataque? |
| redação do tabuleiro (`board_redaction.go`) | — função: um filtro que preserva a ordem | quem olha daqui enxerga isto? |
| decomposição (`breakdowns.go`) | — | como se explica o número na tela? |

**"Que efeitos este personagem tem" tem UMA entrada: `Ruleset.EffectsOf`**, com
os interruptores que ele ligou. Eles são ENTRADA da resolução (`SwitchedOn`), e
não uma segunda passada sobre o resultado; a lista dos que ele pode ligar volta
junto, acesos e apagados. Havia três respostas com fontes diferentes, e a que
não via a Forma Selvagem mandou a manobra da Mesa sem o tamanho da forma.

**O estado do CORPO é coletor**, o último: as mãos ocupadas, as patas armadas e
a forma não são item nem poder, e sim o que o personagem faz com o corpo agora. A flag das
mãos está nas `bodyStateFlags`: ela cala o NÚMERO do Estilo de Uma Arma e não o
interruptor, que fica na tela com o aviso. As outras guardas (`Unless`,
`Requires`) escolhem a variante de um interruptor e tiram o termo da oferta.

### Os componentes são agrupados por PERGUNTA

Um componente junta o que se lê junto: o `hitVerdict` do ataque carrega o d20, o
total e se acertou. Um campo por componente seria a struct de volta, com cerimônia.

### O ataque em sistemas, e a única ordem que a rede NÃO pegava

- **O `d20` entra por parâmetro e os dados por função** (`JudgeAttack`, `RollAttackDamage`), para
  cada caso do livro ser um teste com o número escrito à mão. O `attack.go` só
  tem o vocabulário da fronteira e a montagem do mundo.
- Os casos do livro prendem quase toda a ordem; que cada sistema escreveu o
  componente dele prende o `TestEveryAttackSystemWritesItsComponent`, com um
  CENÁRIO por sistema, porque alguns só agem numa metade do dado.
- **Suprimir é write-once, e a PRIMEIRA razão é a que fica** (`suppress`), no
  ataque e na resolução: um sistema que passe depois não troca o motivo pelo dele.

**A parcela que NÃO entrou vai para a conta da ficha**, e só ela: a que perdeu o
empilhamento recebe `OutOfTheSum` com a frase, e chega à tela pelo
`AggregatedStat.Dropped` e pelo `rowsOf`, marcada (`BreakdownContribution.Dropped`).
A frase nomeia o vencedor (p226), menos na condição, que tem regra e página
próprias (p394) e vem toda de uma fonte só. A redução de PM que perde a disputa
sai marcada pelo `ForSpell`. **O fator, o dado extra e a flag também saem da
pilha, e não são parcela descartada**: foram para outro lugar, e mostrá-los como
"não entra" seria falso. Quem soma as parcelas da conta pula as marcadas.
- **A notação de dano só é lida no tempo do dano**: julgar o teste não a lê, e o
  `RollAttackDamage` e o `DamageToRoll` falham num `"1d"` do catálogo sempre.

### A ORDEM dos sistemas é a regra, em toda fase

O oráculo não cobre ordem (nenhuma fixture tem todas as fontes juntas). Guarda
por fase: **coleta**, `TestEveryCollectorLandsInTheDeclaredOrder`; **resolução**,
`TestAFactorWhoseConditionFailsDoesNotApply` (colher o fator antes de julgar a
condição, preso pela CONSEQUÊNCIA, que sobrevive a uma reescrita dos sistemas);
a **derivação** é função, e o deslocamento não compila sem a carga; a **redação
do tabuleiro** é filtro, e a ordem de desenho continua presa pelos dois guardas
dela.

**Acrescentar uma fonte NÃO faz o guarda da coleta reprovar**: ele só mede os
pares que o DADO dele põe na mesma ficha, então o `everyCollectorCharacter`
cresce junto com o `collectionSystems`. Controle: trocar duas linhas da ordem
tem de reprovar nomeando as duas espécies fora de lugar.

### O PODER é uma coisa; a CONCESSÃO dele é outra

O `transcript.ClassPowers` tem o **verbete** (sem `className`, com a regra: nome,
descrição, página, bloco de escolha) e a **concessão** (com `className`, o nível
ou a escolha que destrava, e um `powerUid` apontando para o verbete). **A regra
é escrita uma vez, no verbete**; copiá-la para cada classe que concede o poder
dá duas regras com o mesmo nome.

**Quem resolve são DOIS pontos, um por leitor**: o `domain/book`, para a tela, em
`resolvedClassPowers`, que funde a concessão sobre o verbete inteiro, uma vez para todos os leitores do pacote; o
MOTOR, na carga do catálogo, em `resolveClassPowerPointers` (a concessão sem nome ou sem modificador próprio
herda os do verbete). Os dois leem o mesmo `transcript.ClassPowers`, mas fundem campos diferentes em structs
diferentes, e por isso cada um tem a sua fusão.
`TestTheAttributeIncreaseLandsOnTheChosenAttribute` prende que o ponteiro chega
à ficha. **Antes de mudar a forma de um recurso, ache os leitores pelo nome
dele** (`git grep 'transcript.ClassPowers'`, e `git grep '"class-powers"'` para os guardas que ainda leem o
JSON), e não pela memória.

### O verbete tem DOIS identificadores, e eles têm papéis opostos

- **`id`** é o SLUG, o PÚBLICO: `[a-z0-9-]`, único no recurso (`esquiva`,
  `bencao-do-mana`). A URL (`/<recurso>/<id>`), o `grep` e a fixture o usam.
  Muda quando o nome muda.
- **`uid`** é a IDENTIDADE (`pwr_k3m9x2ft4q`): o banco o guarda, e um catálogo
  aponta para outro por ele. **Nunca** muda, e é opaco porque um id derivável do
  nome volta a mudar quando alguém "corrigir" a derivação.

Cunhar é `go run ./cmd/mintuids --aplicar` (de `engine-go/`; sem a flag, só
relata), e ela só CRIA. O escopo (quais arquivos e caminhos têm verbete) mora só
no `cmd/mintuids` e **não se repete em Go**: os guardas de
`domain/catalog/uid_rules_test.go` (`TestEveryCatalogEntryCarriesAUid`,
`TestNoUidNamesTwoDifferentThings`, `TestNoUidEverChanges`) conferem o resultado
contra `testdata/uid_baseline.txt` sem saber o escopo. **Verbete NOVO entra na
base quando alguém a regerar; o que reprova é um uid EXISTENTE mudar** — o banco
perde a referência e a ficha deixa de achar o verbete, sem erro.

#### Endereço não carrega RÓTULO, e a coincidência esconde isso

- O `TestEveryCatalogIdIsASlug` varre todo objeto com `id`, sem linha de base; o
  ponto é namespacing e passa (`class.barbaro.impeto`).
- **Um renome de chave preservou o comportamento quando o diff do oráculo não
  tem NENHUMA linha de número.**
- **Escolha guardada como JSON dentro de uma string também é ponteiro** (o
  `"race":"Lefou"` do `secondaryRaceChoices`), e varredura de campo não a
  alcança: renomeou chave, procure ali também.

### O bônus CIRCUNSTANCIAL já tem vocabulário — não invente um

Antes de acrescentar forma ao `Modifier`, veja se não é `context` com nota (o
interruptor que a PESSOA liga), `against` com traço ("contra o quê") ou
`terrain` (o tipo de terreno). **Cada `against` é um interruptor**; o que se
liga JUNTO divide uma flag (`flagOn`), como a Marca da Presa e os acréscimos
dela. Quase sempre falta o dado, não o motor. Erros que um teste só de números
não vê:

- **Alvo que já É o escopo dispensa condição**: "+2 em testes de ataque para
  derrubar" (p125) é `maneuver:derrubar`, sem `condition`. Opt-in para uma
  circunstância já escolhida faz valer de menos; circunstância sem interruptor
  faz valer de mais.
- **"Resistência a X +N" é bônus em TESTE (`resistance`), não redução de dano**
  (p226).
- **A manobra é teste OPOSTO (p234), e o alvo diz o lado**: `maneuver:<nome>` é
  quem ATACA (o +2 do `Derrubar Aprimorado`); com `scope: "defense"`, quem
  resiste (o +5 do `Desejo de Liberdade`, p89). O escopo entra na CHAVE do
  efeito, ou os dois somam no mesmo balde.
- **Para escolher o alvo, pergunte "que OUTROS números saem desse mesmo
  teste?"**, não só que teste se rola: a manobra é teste de Luta, e um bônus
  defensivo em `expertise:Luta` sobe o ataque da arma. Recorte fino pede alvo
  próprio.
- **Número impresso SEM alvo não vira modificador**, e o motivo fica escrito:
  penalidade que o motor não aplica (o "Água no Feijão": um +5 valeria sempre
  por um –5 de fabricação raro) ou TESTE que o livro não define (o "Vendedor de
  Carcaças"). Guarda: `TestEveryBonusAnOriginUniquePowerPrintsBecomesAModifier`,
  lista de PERMITIDOS com o POR QUÊ de cada linha.

### O DANO TEM TRÊS PARCELAS, e só uma multiplica no crítico

A p231: *"Multiplica os DADOS de dano do ataque (incluindo quaisquer aumentos
por passos) pelo multiplicador da arma. Bônus numéricos de dano, **assim como
dados extras**, não são multiplicados."*

| parcela | onde mora | multiplica? |
|---|---|---|
| os dados da ARMA | `WeaponCard.Damage` ("1d8") | **sim** |
| os dados EXTRAS de um encanto | `WeaponCard.ExtraDamage`, com o TIPO (é ele que diz à resistência a fogo onde agir) | não |
| o bônus numérico | `WeaponCard.DamageBonus` | não |
| o que só vale no crítico | `WeaponCard.CriticalBonus` | não, e fora do crítico nem existe |

**Estas duas formas do `Modifier` não são parcela da pilha**: o
`harvestWeaponRiders` as tira do mundo ANTES do `deferConditionals`, senão o
`onCritical` (condição que **não se liga**) viraria interruptor na aba Efeitos e
o dado extra somaria como `amount` ZERO (`weapon_riders_rules_test.go`):

```
{"target": {"k": "damage", "damageType": "fogo"}, "dice": "1d6"}
{"target": {"k": "damage"}, "amount": 10, "condition": {"c": "onCritical"}}
```

**O que denuncia o erro aritmético é a CONTAGEM de dados, não o total**: crítico
x2 com arma flamejante é 2d8 + 1d6, e 2d8 + 2d6 também dá total plausível. Por
isso o dublê do `attack_rules_test.go` estoura quando a regra pede um dado a
mais do que o caso preparou.

### O DANO QUE O ALVO SOFRE passa pelo corpo dele antes da RD

Três alvos com o tipo de dano no `damageType`: `damageTakenPerDie` (+N por
dado daquele tipo: Ossos Frágeis, Sangue Frio), `damageImmunity` e
`magicDamageHeals` (Fonte Elemental). A Evasão é flag (`evasao`,
`evasao-aprimorada`). O `DamageTakenOf` lê os quatro de uma vez.

O tipo de dano é a PALAVRA do livro, com acento, e o motor compara a palavra: "perfuração" na arma, na magia, no perigo e na
redução. A tela a escreve como ela vem, sem tabela no meio. O golpe
que fere de dois jeitos ("corte ou perfuração", a alabarda) só é reduzido por quem reduz os dois, pelo menor valor. Guarda: `TestEveryDamageTypeIsSpelledLikeTheBook`. A Forma Selvagem
gravada com a grafia antiga se corrige na leitura (`engineShape`), porque a linha do tempo não se reescreve.

- **No golpe de uma ficha em outra** o app sabe o tipo e os dados, e o
  `theTargetsBodyTakesIt` aplica: a imunidade come a parcela do tipo, o +1
  por dado soma ao tipo dele, e só então vem a RD. A cura pelo dano mágico não
  entra — o golpe não diz se o dano é mágico.
- **A RD que o golpe IGNORA sai da RD, e não do que ela absorveu** (`WeaponCard.IgnoresDamageReduction`,
  alvo `ignoresDamageReduction`): o Punhos de Adamante no desarmado (p77) e o Romper Resistências no Ataque
  Especial (p66). A RD 12 ignorando 10 é RD 2 ANTES de encontrar o dano — tirar os 10 do que a RD 12 já comeu
  zera a absorção de um golpe de 7, que é o caso que o teste prende. Os pontos saem da geral primeiro e o resto
  das RDs por tipo (`withoutIgnoredReduction`). A carta do mestre escreve "ignorando 10" na linha da RD mesmo
  quando ela não come nada, para ele saber por quê.
- **Fora do golpe** o dano chega pela mão do mestre, sem tipo, e o app DIZ em
  vez de aplicar: a folha do combatente na mesa e a faixa da bola de fogo
  mostram ao mestre como o dano atinge aquela ficha. Só ao mestre.

### A escala por PATAMAR, e o `default` que engole o `per` desconhecido

`scale.per: patamar` multiplica pelo ORDINAL do patamar (1 iniciante, 2
veterano, 3 campeão, 4 lenda): o "Coração Heroico" (p91) é um modificador só,
`maxPm 3`, dando 3/6/9/12. O `levelStep` não serve: os limiares (5, 11, 17) não
são passo fixo. **O `switch` do `evalModifierScale` tem `attribute` no
`default`**: um `per` desconhecido lê `attrTotals[""]`, acha zero, e o
modificador some sem erro. Guarda: `TestNoCatalogScaleIsOneTheEngineCannotRead`.

### O poder geral chega por mais de uma via

A vaga da classe, a origem (que deixa escolher ou dá pelo nome) e a habilidade de raça (o Versátil, a Memória Póstuma, a troca da
Deformidade) dão o MESMO poder. Regra que pergunta por um poder geral ou da Tormenta pergunta ao `Ruleset.PowersHeld`, ou ao
`HoldsGeneralPower`, e nunca à coluna `classPowers`: quem lê só a coluna acerta na classe e erra calado nas outras. A aba
Poderes veste essa mesma lista com o nome, o texto e a página (`generalPowersHeldBy`), e o poder de duas vias é uma linha só. O poder de
CLASSE é o `ownedPowersOfEveryClass`, que conta o nível nela.

O que a origem dá pelo nome já soma modificador com ela, e por isso quem SOMA o pula (`HeldByOriginName`). O poder que a
ficha tem por duas vias conta uma vez, e a escolha repetida continua permitida. Regra nova desse tipo entra na tabela do `TestEveryProvenanceOfAGeneralPowerGivesTheSameSheet`.

### A habilidade que CRESCE com o nível, e o treino

Em que níveis uma habilidade de classe ganha um degrau responde o `book.GrowthLevels`, onde quer que o verbete o escreva
(impulso do golpe, situacional, ativação ou escolha contada). O degrau às vezes tem verbete próprio (o Ataque Especial +8)
e às vezes não (a Fúria), e quem o vende é sempre a habilidade de base: o `book.GrownAbility` liga um ao outro.

O personagem que treinou a habilidade do próximo nível (p277) a tem um nível à frente, e só ela. Quem pergunta o nível na
classe para um PODER passa pelo `engine.Training.ClassLevelOf`, e nunca lê `class.Level` direto: o treino sumiria naquela
conta. O `TestEveryGrowthOfAnAbilityIsTrainedOneLevelBefore` varre o livro.

### O poder da Tormenta CRESCE com os outros

`scale: {per: tormentaPowers, step: 2}` é o "+1 para cada dois outros poderes da Tormenta" (p136-137): o `amount` é o que o
poder dá sozinho, e o mesmo tanto entra a cada `step` outros. As Asas Insetoides dão 9m e crescem 1,5m, e por isso
escrevem o `each`. Quem resolve é o `Ruleset.GrownByTormenta`, em dois momentos: na coleta, para o poder que vale sempre,
e no uso (`Decision.SpendTheUse`), para o que custa PM, cujo efeito guarda o número de quando foi usado.

A conta dos poderes é a do `PowersHeld` (`tormentaPowersHeld`). O bônus de perícia da Deformidade conta como
poder da Tormenta para o crescimento, e nem ele nem o poder que o trocou contam para a perda de Carisma (p24).

"Quatro outros poderes da Tormenta" é pré-requisito, e a ficha o ESCREVE sem barrar, com quantos faltam (`requirementsFor`,
sobre o `Ruleset.TormentaPowersBesides`): quem decide se o poder vale é o mestre.

Para achar um poder no PDF, case por `bookpdf.Key` **dentro da página que o
catálogo declara**: o nome vem em VERSALETE (caixa baixa no `pdftotext`), e o
capítulo tem a TABELA de pré-requisitos antes dos verbetes.

### A SOMA DE ATRIBUTO: o `scale` fora dos vitais

"Você soma seu X em Y" é `scale: {per: attribute, attribute}` num alvo qualquer;
o `cap: classLevel` o limita ao nível NA CLASSE que concede o poder (p226), só
onde o verbete escreve "limitado pelo seu nível" (a Presença Paralisante e a
Mente Criminosa não são).

- **Ela se resolve numa SEGUNDA passada** (`EffectsOf`), porque o número é o
  atributo EFETIVO, com os itens. Por isso uma soma não mira atributo
  (`TestNoAttributeSumTargetsAnAttribute`).
- **O atributo negativo SUBTRAI** (decisão do dono): o livro não tem regra
  própria e usa o valor como é — "10 + sua Destreza" (p106).
- **A Defesa do escudo mora na mesma passada**: `scale: {per: shieldDefense}`
  vale o que o escudo EMPUNHADO pôs na Defesa — as parcelas que vêm do verbete
  dele, com melhoria e encanto (a Solidez, p55 e p66). Sem escudo na mão ela
  sai, em vez de virar "+0". Ela mira a resistência, que a Defesa não lê.
- **A trava que nomeia duas coisas usa `flags`**: o `flagOff` cala se QUALQUER
  uma estiver posta ("de armadura pesada ou na condição imóvel", p47); o
  `flagRequired` pede todas. A condição Imóvel (e quem a contém) levanta a flag
  `imovel`. **Uma FLAG com essa trava** (a Evasão) só acende no fim, pelo
  `harvestFlags`: o `raiseFlags` pula a flag que pergunta por outras flags,
  senão ela ficaria acesa mesmo calada.
- **O dano por TIPO de arma** cai nos escopos `melee-light-or-agile` e `ranged`
  (arremesso e disparo, p142), lidos pela carta da arma junto do `DamageOwn`. O
  ATAQUE por escopo de arma (o `weapon:<id>` do Foco em Arma) é o `AttackOwn`,
  que a decomposição da tela soma. O ataque, o dano, o passo de dano e o
  multiplicador somam por TODO escopo da carta: o da arma, o da arma BASE do item
  específico (a Azagaia dos relâmpagos é uma azagaia, decisão do dono), o tipo
  (`melee`, `thrown`, `fired`), as armas de fogo (`firearm`, pela categoria) e o
  da Fúria (`rage`). A Fúria tem escopo PRÓPRIO porque é "corpo a corpo" (p40) e
  a Fúria da Savana a leva ao arremesso (p42) sem levar junto todo bônus corpo a
  corpo; o degrau pago e a Fúria Titânica, que copiam e dobram a Fúria, seguem o
  escopo dela.
- **O atributo da carta se troca por quem "pode"** (`weapon_attribute.go`): a Destreza pela arma ou pela
  Acuidade (p145), e a Inteligência pela licença `weaponAttribute` que o catálogo declara — o alcance, a conta
  (ataque ou dano) e a frase —: o Armeiro, corpo a corpo, no ataque e no dano (p68), e a Balística, à
  distância, no ataque (p69). O motor não conhece nenhum dos dois pelo nome. A carta fica com o maior, pelo
  `licensedAttribute`, só na arma empunhada, e cada conta decide sozinha (decisão do dono): a adaga ataca
  pela Destreza e ainda pode somar a Inteligência do Armeiro no dano, no lugar da Força. Ela diz quem trocou
  (`DexBy`; a frase da licença em `AttributeSwapNote`, e o atributo e a frase do dano em
  `DamageSwapAttribute` e `DamageSwapNote`) para a ficha escrever o atributo e o porquê, sem supor qual.
- **O outro uso da arma mora dentro da carta dela** (`WeaponCard.OtherUse`,
  `otherUseOf`), e o índice da carta é o da mão: toda arma corpo a corpo se arremessa,
  com −5 se não tiver alcance (p143) nem o encanto Arremesso (p335, decisão do dono), e
  a Azagaia bate com −5 (p146). O pedido leva
  `OtherUse`, e a proposta o congela para a decisão e o dano. O impulso só corpo a
  corpo é recusado no uso à distância (`RefusesBoost`), para não cobrar PM em troca de nada.
- **O preço do impulso é da CARTA** (`WeaponCard.BoostPM`): a arma Harmonizada tira 1 PM da
  habilidade escolhida nela, só no golpe com ela (p165, `boostCost` com o poder no `Name`, preenchido
  pelo `FromChoice: boost`). A habilidade é um poder com impulso ou um encanto da própria arma com gasto
  (decisão do dono); no encanto, o `Name` é o id do encanto, porque a arma já é a da melhoria. Os cortes não se acumulam e o custo não desce de 1 PM, como no da magia
  (p226). A proposta cobra a carta do golpe, e a linha de ataque mostra o preço de cada degrau naquela
  arma, porque o piso tira a conta da linha reta.
- **O acréscimo pago do impulso é um poder com `BoostAddOn`**: o Romper Resistências (p66) diz o impulso em
  que entra, o PM a mais e os modificadores que liga. O pedido leva `BoostChoice.AddOn`, o motor soma os
  modificadores à carta como mais um item e o PM ao `BoostPM`, e recusa o acréscimo de um poder que a ficha
  não tem. A oferta do impulso o lista (`BoostOffer.AddOns`), e só é oferecido a quem o tem.
- **O dado e o preço do impulso mudam de fora dele** (`boost_changes.go`). A Arma Sagrada (p82) é do poder
  (`FavoredWeaponDie`): o Golpe Divino rola d12 só na carta da arma preferida da divindade, e o motor monta o
  pedido duas vezes e fica com a carta da preferida do segundo. A forma do Vingador Sagrado (p84) é do EFEITO
  que o gesto deixa (`boostExtraDice`, `boostCostHalved`): mais dois dados na contagem, e não dois por degrau,
  e o custo pela metade para baixo, que disputa com o corte da Harmonizada em vez de somar (p226). O que o
  degrau compra também é da carta (`BoostBuys`), porque o "+1d8" da oferta mentiria na arma preferida.
- **A arma preferida da divindade vem do catálogo pelo NOME** (`engine.favoredWeaponsFromBook`): o verbete do deus a
  escreve como o livro, e o item é achado pelo nome. Um nome que não acha uma arma só reprova a montagem do catálogo,
  com o deus e o nome. O "todas" de Nimb (p102) fica fora: é o mestre quem diz.
- **O que é da ARMA fica nas cartas dela**: a melhoria e a falta de proficiência
  moram em `attack:weapon:<id>`, e não na perícia (`mirrorWeaponAttackMods`). Luta é
  uma só para a mão inteira, e um bônus nela sobe a arma da outra mão. O dano, a
  margem, o multiplicador, a condição anunciada, o não letal e as linhas da
  Tabela 5-3 que a arma ignora (a Caçadora, p335) vão para o `weapon:<id>` dela
  (`onThisWeapon`): a Cruel, a Sanguinária, a Piedosa e a Caçadora da espada não
  valem para a adaga da outra mão, nem para o ataque desarmado. Duas armas com o
  mesmo id dividem o escopo. A linha ignorada sai do ataque antes da soma
  (`dropWhatDoesNotReachThisWeapon`) e fica só o nome, "cobertura leve anulada
  pela Caçadora", para o mestre que a pintou no tabuleiro; a de corpo a corpo num
  disparo some calada, porque não alcançou a arma. A cobertura total não está
  entre as anuláveis, porque não é penalidade (p239).

### A devoção é fonte da coleta, e não só de PV e PM

O poder concedido do devoto é FONTE da coleta (`godPowerActiveItems`) e chega a
qualquer alvo; o `vitalGrantMods` continua somando PV e PM, sem duplicar.

### O nível que vale para um poder

O poder de classe conta o nível NAQUELA classe, e todo outro, o do personagem (p224, p226). Isso vale para o teto, para o
gasto e para a quantidade: a Alma de Bronze (p41) e a Armadura da Honra (p53) dão PV temporários pelo nível da classe
(decisão do dono, porque a p226 só fala de limite). O Bárbaro 5/Guerreiro 5 tem a Fúria de um bárbaro de nível 5.

- **Na ficha, quem responde é o `sheet.PowerLevel`**, já com o treinamento (p277). `dto.Level` numa conta de poder acerta
  a ficha de uma classe só, e é por isso que o erro passa despercebido.
- **No motor, o poder de classe leva o nível junto** (`classPowerAtLevel`), e o PV e o PM que ele dá crescem pela classe
  do `vitalGrant`: o Poder Mágico (p38) é por nível de arcanista.

**Soma só o concedido que a ficha pode ter agora** (`grantedPowersInForce`): o
do deus dela, e o da lista que uma regra ligada da mesa empresta. O guardado
fora disso — a regra que deixou de emprestar, o de outro deus de uma ficha
antiga — fica na ficha e não soma; é o que deixa o comando da regra gravar só o
fato da campanha ([ADR 0014](../../adr/0014-a-transacao-so-grava.md)).

**O símbolo sagrado é de um deus, e só vale para o devoto dele** (p157). O deus é a escolha do item
(`CharacterItem.Choice`), e o modificador que depende dele traz `FromChoice: god`: o `chosenByTheItem`
o deixa passar quando o deus do item é o da ficha, e o tira quando não é ou quando ainda não há deus. Não
é condição nem interruptor, porque a resposta não muda durante a cena: quem escolheu o deus foi o jogador,
na Mochila. O Símbolo abençoado "conta como um símbolo sagrado" (p345) carregando no verbete os mesmos
modificadores, e os dois acendem a flag `simbolo-sagrado-empunhado` quando estão na mão — é ela que o efeito
de cena do Símbolo Sagrado Energizado pede (p58), e por isso o símbolo de outro deus não o energiza.

### O parceiro é fonte da coleta, depois da classe

O poder que dá parceiro o DECLARA (`Partner`, com os níveis em que ele muda de patamar), e pode ser de classe,
geral (o Parceiro, p130), o poder único da origem (o Amigo Especial, p85) ou o poder concedido (o Zumbificar, p136).
O patamar do poder de classe conta o nível NA CLASSE que o concede; o do poder geral e o do concedido, o nível do personagem, porque não há classe. O tipo sai da escolha do poder; o `Type` do próprio `Partner` é o
tipo de quem não escolheu — o fixo (o Homúnculo é sempre ajudante, p69) ou o que o livro dá até o mestre dizer outro
(a Montaria do cavaleiro é um cavalo, p55). O que cada tipo dá em cada patamar é do catálogo
(`transcript.PartnerTypes`, p260-262). O `PartnersOf` devolve a lista que a ficha mostra e o limite do patamar
do PERSONAGEM (`PartnerLimit`), e a ficha escreve o limite que recebeu em vez de recontá-lo; o
`partnerActiveItems` é a fonte da coleta, que só põe o bônus de quem cabe. **Quem cabe se decide num passo só**, o
`seatPartners`, depois de as fontes (`partners_from_powers.go`, `partners_bought.go`, `partners_from_spells.go` e `partner_loans.go`) montarem os parceiros sem vaga; o veredito da
montaria e o benefício vêm depois dele. **O que passou do limite continua na lista e não soma** (p260): a ficha o mostra marcado, e quem
fica de fora é quem chegou depois: na ordem em que a ficha PEGOU os poderes, que é a da lista de poderes dela e
não a do catálogo, e, dentro de um poder, na ordem das escolhas. O tipo sem bônus constante (o ajudante, o dado do
fortão) também ocupa vaga, com o benefício em palavras no `Unmodeled` do patamar. O Companheiro Animal do druida se repete, mas com "companheiros diferentes" (p61), e para a ficha o tipo é a
única identidade dele: a escolha recusa o tipo repetido (`companionPicksFit`), e a pergunta de se dois bônus do
mesmo tipo se acumulam não chega a existir.

**Um poder pode APRIMORAR o parceiro que outro deu** (o Companheiro Animal Aprimorado, o Mágico e o Lendário,
p62): o `Partner` dele traz `Upgrades`, o poder que deu, e `Gives`, o que dá. O segundo tipo (`PartnerSecondType`)
entra na lista de tipos do MESMO parceiro, no patamar dele, e o parceiro continua ocupando uma vaga só; a escolha é
o PAR "companheiro:tipo novo" (`PowerChoice.PairsWith`), e os pares que a ficha pode escolher — um por companheiro que ela tem e tipo que ele
ainda não é — saem de um lugar só, o `PowerChoice.PairOptions`: a tela os desenha, e a ficha e a semente conferem
por pertença. O dobro (`PartnerDoubled`) vale só para o tipo ORIGINAL,
o primeiro, e a escolha é o companheiro (`AmongPicksOf`). O aprimoramento de um companheiro que a ficha não tem não
acha ninguém, e a escolha o recusa ao gravar. O terceiro jeito, `PartnerBenefit`, não pede escolha: soma os
`Modifiers` do aprimoramento ao parceiro que ele aprimora (a Montaria Corajosa, p54, dá +1d6 no dano corpo a corpo).

**O parceiro ESPECIAL não tem patamar e não ocupa vaga** (o escudeiro e o pajem, p54; o animal do Amigo Especial,
p85; o familiar, p38). O tipo dele é `PartnerType.Special`, com o benefício no único patamar, o sem nome, e o poder
que o dá não declara níveis (`TestEverySpecialPartnerHasNoTierAndEveryOtherHasTiers`). O `PartnersOf` o lista sem
gastar vaga, e ele sempre soma, mesmo chegando com o limite cheio. **A escolha do poder nem sempre é o tipo**: no
Amigo Especial ela é a perícia do animal, o tipo é o fixo, e a perícia entra no alvo do bônus pelo
`expandChoiceModifiers` (`partnerSource.pickedIsTheType`). O benefício que fala do "atributo-chave" (o rato e o sapo
do familiar) se escreve com `KeyAttribute`, e o motor o troca pelo atributo de conjuração da classe que deu o
parceiro. O PV e o PM que um parceiro soma chegam ao máximo pelo `vitalGrantsOf`, o mesmo cano da regra da mesa,
porque o máximo é derivado à parte da coleta. O benefício que custa PM é gesto, no lugar em que a escolha já
acontece: a coruja é aprimoramento no diálogo de conjurar e o corvo é gasto de PM do teste de perícia, e os dois só
existem com a espécie escolhida (`WhenPicked`).

**O parceiro que VEM E VAI só soma enquanto o efeito que o chamou vive** (decisão do dono): o Antigo Mestre surge
por uma cena (p94), Amigos no Porto ajuda por um dia (p47) e o povo da Autoridade Feudal e o membro da corte do
Título acompanham até o fim da aventura (p54, p55). O `PartnerGrant` do poder diz qual ativação o chama (`PresentWhile`), e a ativação é uma concessão
`book.GrantPartner`: o gesto Usar cobra o custo e grava uma linha em vigor sem modificador nenhum, com a duração do
livro. Sem essa linha, o `PartnersOf` monta o parceiro AUSENTE (`Partner.Absent`): ele fica na lista, sem vaga e
sem bônus, para a folha dizer que ele pode ser chamado e a montaria ausente recusar o Montar. Ele sai como qualquer
efeito: pelo fim da cena, pelo descanso, ou pelo Tirar dos Efeitos. A duração "até o fim da aventura" (`adventure`)
não tem quem a expire sozinho, porque nada na ficha marca o fim de uma aventura; quem a tira é a mesa. O tipo é a
escolha do poder, como no Parceiro, e sem ela o poder não dá parceiro nenhum, nem ausente. O Usar recusa antes de
cobrar, e a mesma lista põe o tipo que falta nas pendências do Escolher: os dois perguntam ao `PartnersOf`, pelo
`PartnerCalledBy`, e não a uma segunda conta. O patamar é o que o livro fixa,
num degrau só no nível 1. O que não ocupa vaga sem ser especial — o Antigo Mestre, que tem patamar — é
`PartnerGrant.OutsideLimit`. As duas pontas, o parceiro e a ativação, só se ligam pelo id, e quem confere que as duas
existem é o `TestEveryPartnerCallLinksAPowerAndItsActivation`. A Montaria Sagrada (p84) é um deles: ela só está com o
paladino depois de invocada, até o fim da cena, e quem estava nela desmonta quando ela vai embora, para a próxima invocação
chegar sem cavaleiro. Isso é do banco, e não de cada gesto: o Montar grava o "montado" preso ao efeito que sustenta
a montaria (`Partner.PresenceEffectID`, `character_riding.presenceEffectId`), e o efeito que sai — pelo fim da cena, pelo
descanso, pelo Tirar ou por um caminho que ainda não existe — o leva em cascata. A variante mundana do livro, em que o animal já está com ele, é
**regra da mesa** (decisão do dono), e serve a qualquer parceiro chamado: o efeito `RuleKeepsPartner` nomeia a
ativação, e o parceiro que ele mantém nunca fica ausente (`Partner.KeptBy`, que a folha escreve). O Usar desse
poder recusa sem cobrar, porque não há quem chamar.

**A FORMA do parceiro é um tipo a mais enquanto o efeito do Usar vive** (decisão do dono): na forma guardiã, o
Homúnculo (p69) é também guardião iniciante até o fim da cena. O `PartnerGrant.Shape` diz o tipo e a ativação, e a
ativação é uma concessão `book.GrantPartnerShape`, que grava a linha em vigor como a chamada grava. O `shapePartner`
põe o tipo no MESMO parceiro, que continua numa vaga só; um segundo parceiro disputaria o limite. O Usar da forma
custa PV (`Activation.HPCost`): o `dieRoller.theHPCost` rola o dado, ou confere o total que a mesa rolou na mão,
ANTES de o PM sair, para o total impossível ser recusado sem cobrar nada; o PV sai como o Dano da ficha, a poça
temporária primeiro (p106), e a rolagem vai à faixa da magia como o PV que um poder custou (`live.RollOfThePower`),
na mesma transação do uso. A
faixa leva a ORIGEM da rolagem em `SpellCastRoll.Source` — a magia, o poder, a origem da marca do perigo —, e quem
diz o que ela é, é o `Kind`; o nome da família ficou o da magia, que foi a primeira.

**O parceiro chamado pode se SACRIFICAR pelo dono** (decisão do dono): o cadáver do Zumbificar (p136) é destruído e
o devoto sofre só metade do dano, arredondada para baixo (p226). O `PartnerGrant.Sacrifice` escreve o que se
sacrifica ("o cadáver"), e o `Partner.Sacrificable` diz quando: presente, chamado pelo Usar e não mantido pela regra
da mesa, porque o sacrifício leva o efeito que o chamou e o mantido não sairia com ele. O diálogo do PV oferece o Dano
que sacrifica ao lado do Dano, e o `SacrificeThePartner` tira a metade e o efeito na mesma transação. O que diz se o
parceiro chamado está presente, e o que a presença permite, mora em `partner_calls.go`.

**O Título (p55, p80) chama o parceiro OU dá a renda**, a cada aventura e à escolha da mesa (decisão do dono). O
parceiro é o membro da corte, veterano do tipo que o Título pede no Escolher, chamado pelo Usar até o fim da aventura.
A renda é um segundo gesto na folha do poder: o `Activation.IncomePerLevel` diz quanto por nível na classe, o
`sheet.IncomeOf` faz a conta, e o `character.Commands.ReceiveTheIncome` confere a posse e soma ao dinheiro pelo `ChangeMoney`. O
botão não leva o valor, para quem recebe não dizer quanto. A renda é um gesto AO LADO do Usar, e não um jeito de
pagá-lo: o `powerGesture` a põe junto de qualquer Usar, e a folha do poder diz o saldo junto dela, para um segundo
toque por engano se notar pelo número.

**A montaria só dá o benefício MONTADA** (p261). A espécie é o tipo dela (`PartnerType.Mount`, com os tamanhos), e o
patamar traz o deslocamento e o voo. O `settleTheMount` dá o VEREDITO num lugar só: se o parceiro se monta
(`Rideable`; o grifo filhote, não), em que porte leva o personagem, por que não pode montá-lo agora
(`Partner.MountRefusal`, com a página) e se ele está nele (`Mounted`). `Character.Mount` guarda a chave do parceiro,
e montado só vale o que cabe no limite e é maior que o personagem, no tamanho que ele tem agora: o da Forma Selvagem,
quando ela o muda (`sizeKeyOnFoot`), e por isso o druida que vira Grande deixa de montar o cavalo. O
benefício da espécie, e o que um aprimoramento soma a uma montaria, ficam em `WhenMounted`, fora do bônus do parceiro. **Tudo o que estar montado faz tem UMA fonte na coleta**, o
`ridingAsAnItem`: o `WhenMounted`, o deslocamento da montaria no lugar do da raça, o tamanho dela na Furtividade e o
−2 no ataque à distância que o Ginete tira. A conta da ficha os mostra juntos, com o nome "Montado". A folha
mostra a recusa do parceiro e o gesto devolve a mesma (`Partner.MountRefusal`, achada pela chave no `partnersOnSheet`): uma condição
nova de montar entra no `settleTheMount`, e as duas pontas a recebem juntas.

**A magia que traz parceiro grava a lista na linha em vigor** (Aliado Animal, p178; Montaria Arcana, p199). O
verbete declara os tipos e o patamar (`Spell.Partner`), e o aprimoramento, o que muda neles (`SpellAugment.Partner`).
O `sheet.partnersCalledBy` confere os tipos escolhidos antes de cobrar e monta os `engine.EffectPartner`, e o
`spellPartners` os lê das linhas. Conjurar de novo acrescenta à lista da linha de mesma duração, e por isso a posição
não se reaproveita: a chave da montaria a leva (`SpellPartnerSource`). A magia do dia não encurta a permanente, que é
outra linha. O parceiro da magia disputa a vaga por ÚLTIMO, porque o que a p260 deixa de fora é "o temporário além do
limite". A penalidade de PM do permanente (`EffectPartner.MaxPmPenalty`) sai na coleta pela linha em vigor
(`permanentPartnerItems`), com ou sem vaga, e chega ao máximo pelo `vitalGrantsOf`. Toda magia que fala em
parceiro traz um (`TestEverySpellThatSpeaksOfAPartnerBringsOne`).

**Parceiros não acumulam entre si** (p226): o que o tipo do parceiro dá vai no balde `partner`, em que vale o maior de cada
número, e a conta da ficha mostra o que
ficou de fora, que a linha do parceiro lê dela (`PartnersWithOutdone`). O que um PODER soma ao parceiro fica fora do balde, porque a fonte é
a habilidade.

**A SUSTENTADA que traz parceiro troca, e não acrescenta** (p227): conjurar de novo substitui a lista, e a posição segue
contando, para quem montava o antigo não acordar montado no novo (`Decision.dismountTheReplaced`).

**O parceiro pode ter VARIEDADES** (`SpellPartner.Varieties`), cada uma com os tipos dela e, quando o livro o dá, o patamar.
Quem conjura escolhe a dele quando o verbete a pergunta (`VarietyLabel`); sem a pergunta, quem a diz é o aprimoramento.

**Uma linha de `EffectPartner` tem três sentidos**, e quem a lê pergunta ao `Kind`: o parceiro trazido, a melhora num que a
ficha já tinha, e o que só obedece.

**O ELEMENTAL** (Conjurar Elemental, p185) tem uma variedade por elemento, um tipo que vem sempre
(`Always`, o destruidor, com o texto da magia no lugar do dele) e o porte da magia no lugar do da espécie
(`SpellPartner.Size`). O que ajuda outro (`Partner.WithAlly`) fica na lista sem vaga e sem somar.

**O OBJETO ANIMADO** (Animar Objetos, p179) se escolhe pela QUANTIDADE: o grupo de tamanhos (`SpellPartner.Groups`) no
lugar da variedade, e um número por linha dele. A folha e a regra leem as linhas do `CountedPartnersOf`, porque a posição
do campo é a da linha. Como quem conjura escolhe, por tipo, variedade, aprimoramento ou quantidade, é o
`SpellPartner.PickedBy` que diz. A magia `Commanded` deixa mandar cada parceiro ajudar outra criatura (`Decision.SetPartnerHelp`), e
quem estava montado nele desce.

**O parceiro PASSADO a outro personagem** (p260) mora só na ficha de quem o passou, e a do aliado o lê dela ao ser montada
([ADR 0019](../../adr/0019-o-parceiro-passado-mora-na-ficha-de-quem-passou.md)). O `Partner.AsLent` guarda o parceiro como
ele estava, cada tipo no patamar dele, para a conta do aliado não precisar da ficha do dono. O `borrowedPartners` o põe no
fim da lista, e por isso ele disputa a última vaga; o atributo-chave é o de quem ele ajuda agora. O que impede passar é o
`Partner.LoanRefusal`, que a folha escreve e o gesto devolve. O parceiro que sai da ficha do dono, por
qualquer caminho, volta na mesma gravação (`Decision.returnTheGone`), e o que a escolha dele dava ao dono sai junto
(`picksAtHand`). Quem grava avisa cada aliado pela diferença (`tellTheAllies`).

**A magia pode MELHORAR um parceiro que a ficha já tem** (Despertar Consciência, p190): a linha guarda a chave dele
(`EffectPartner.Raises`), e o `raiseThePartners` a aplica antes das vagas. Um tipo passa a ter patamar próprio
(`Partner.tierOf`), e por isso quem lê o patamar de um tipo pergunta a ele, e não ao `Partner.Tier`. O que a magia pode
melhorar é o `PartnerRaises`, que a folha oferece e o servidor confere.

**O SERVO MORTO-VIVO** (p206) tem uma variedade por aprimoramento, com patamar próprio, e o verbete diz quanto ele fica (`SpellPartner.Lasts`), porque a duração instantânea é a da
magia e não a do servo. O que só obedece (`PartnerOnlyObeys`) fica na linha, e o `spellPartners` o pula.
Sacrificar um servo é DISPENSÁ-LO: o dano que ele evita não chega à ficha, e por isso o botão do diálogo do PV usa a
rota do Dispensar, e não a do Zumbificar, que tira metade do dano.

**O animal comprado é parceiro iniciante** (p162), e vem da MOCHILA, não de um poder: o verbete do item declara o
tipo que o animal pode ser (`transcript.ItemPartner`), e o `boughtAnimals` o lista depois dos parceiros dos
poderes; o `seatPartners` dá a vaga a ele como a qualquer outro. Três decisões do dono fecham o que o livro deixa aberto: todo animal da mochila é parceiro; ele disputa o
limite DEPOIS dos parceiros dos poderes, na ordem da mochila; e cada animal é um parceiro, então uma linha com dois
cavalos ocupa duas vagas (a chave leva a linha e a unidade). O animal com dois tipos (o cão de caça: perseguidor
para quem treina Adestramento, montaria para quem é menor que ele) serve ao que o personagem pode usar, e a
escolha do item (`CharacterItem.Choice`) desempata; o motor a relê contra a ficha a cada conta, porque o treino e a
raça mudam depois dela. O que não serve a ninguém fica na lista sem vaga e sem dar nada, com o porquê
(`Partner.Idle`). O cavalo e o pônei sem treino de guerra trazem o Cavalgar CD 20 por rodada em `Partner.Note`,
que a ficha só informa. A folha do animal, na Mochila, é a casa dele, como a do poder é a do parceiro de poder.

### Os acumuladores moram numa entidade SINGLETON

Flags e fatores são do mundo inteiro e ficam numa entidade só (`worldFlags`,
`worldFactors`), o idioma de "recurso" do ECS. Sem ela, um sistema escreveria
numa variável capturada e deixaria de ser função do mundo, que é o contrato do
`ecs.System`.

## O deslocamento é contado em QUADRADOS, e metro é coisa de tela

Todo deslocamento do livro é múltiplo de 1,5m: em metros, arredondaria na
fronteira do JSON e inventaria bônus; em quadrados, fecha exato. É a unidade do
tabuleiro (*"metro é coisa de tela"*, `board_movement.go`, p236), e a metade do
Lento (p395, *"arredonde para baixo para o primeiro incremento de 1,5m"*) vira
divisão inteira.

### A conversão é SIMÉTRICA, e isso não é enfeite

`amountInEngineUnits` na leitura, `amountInBookUnits` na escrita
(`Modifier.MarshalJSON`); sem a volta, reler o que o motor escreveu converte
duas vezes. Quem pega a assimetria é o `roundTrip` dos casos de paridade. A
leitura tem duas portas, o `UnmarshalJSON` e o `modifierFromBook` (o livro lido
em Go), e as duas chamam o mesmo `amountInEngineUnits`.
**O FIO fala a unidade do LIVRO**: o oráculo mostra −3 e +1,5 como a página
imprime, e o diff se revisa contra o livro.

### O modificador que MULTIPLICA

O `engine.Ratio` é um fator racional em inteiros (`{1,2}` metade, `{0,1}` zero)
— o Lento reduz o deslocamento à metade (p395), o Imóvel a 0m (p394), a Alta
Arcana corta o custo em PM pela metade —, num campo PRÓPRIO do `Modifier`: quem
tem fator não é parcela da pilha, o `Amount` fica zero e o valor vai do
`byTarget` para o `ItemEffects.Factors`. Racional porque o motor é em inteiros,
e a divisão inteira em quadrados é o arredondamento que o Lento pede.

**São DUAS FAMÍLIAS, distinguidas pelo ALVO:**

- **Fator de ALVO** (`{k: displacement}`, `{k: pmCost, scope: arcana}`): age
  DEPOIS da soma, sobre a BASE junto ("APÓS aplicar aprimoramentos e outros
  modificadores", Alta Arcana).
- **Fator de FONTE** (`{k: source, name: <id do poder>}`): age na PARCELA da
  fonte, ANTES do empilhamento. A Fúria Titânica (p42) dobra "o bônus que você
  recebe quando usa Fúria": 5 PM gastos dão +10, não o ataque inteiro dobrado;
  com o degrau pago, base e degrau do balde `morale` dobram e o não-empilhamento
  escolhe o maior.

**O fator de fonte se aplica num lugar só**, o `scaleWhatTheSourceFactorHits`,
e é isso que impede de dobrar duas vezes. A Fúria é condicional, e chega a ele
porque o interruptor ligado é ENTRADA da resolução (`SwitchedOn`): o termo
ligado entra no mundo como qualquer outro, e a lista dos oferecidos o traz
aceso.

**Dois fatores no mesmo alvo: vale o MAIS SEVERO, e eles não compõem**, com ou
sem condição — "aplique apenas o mais severo" (p394), *"reduções no custo de PM
não são cumulativas"* (p226); Lento mais Imóvel dá 0m. As reduções que o livro
diz cumulativas são parcelas, e não fatores — ver o custo, logo abaixo.

**O que vale para uma magia é uma pergunta só: `ForSpell(conta, magia)`**, nos
efeitos e na ficha calculada. As três contas são a CD (`spellDC`), o limite de PM
(`pmLimit`) e o custo (`pmCost`), e cada modificador delas diz o que alcança em
campos próprios do alvo — `Tradition`, `School`, `Range`, `Spell`, `ResistanceTest` —, com vazio
querendo dizer "todas". A magia chega como `SpellAt`, e o modificador a alcança
quando ela tem cada campo que ele pede. **Nada de `Scope` nessas contas**: ele
queria dizer tradição num lugar e alcance no outro, e o −1 PM do cajado do poder
caiu entre os dois sem ninguém o ler.

- **A tradição é da CLASSE, não da magia**: a Luz é arcana no arcanista e divina
  no clérigo, e quem a diz é o conjurador (`SpellOnTheSheet.Tradition`). A Alta Arcana corta "suas
  magias arcanas" (p39), os esotéricos arcanos sobem a CD e o limite "em magias
  arcanas" (p160), o cajado do poder corta e sobe as arcanas (p337) e o símbolo
  abençoado corta as divinas (p345).
- **A escola** é a do tomo hermético, "dessa escola" (p160), preenchida pelo
  `FromChoice: school` do verbete com a escolha que o item pede
  (`CharacterItem.Choice`), e a do Especialista e do Mestre em Escola (p38), com a escolha do poder.
  **A magia** é a do Foco em Magia (p131), pelo `FromChoice: spell`, e a do Harmonizado (p165), com a
  escolha que a MELHORIA pede (`CharacterItem.ImprovementChoices`, por melhoria): o tomo hermético
  harmonizado pede a escola e a magia, e uma escolha só não guardaria as duas. Sem magia escolhida, o
  Harmonizado não corta nenhuma. **O alcance** é o do medalhão de prata, "de alcance
  pessoal" (p160). **O teste de resistência** é o do familiar borboleta, cobra e lagarto, que sobem a
  CD "dos testes de Vontade" e dos outros dois (p38): a magia sem teste não o tem, e não é alcançada.
- **No custo, o total já sai pela p226**: reduções de fontes diferentes não se
  acumulam (`pmCostDispute`), e a que perdeu aparece riscada na conta. O mosaico "Custo PM" e a conjuração leem o mesmo
  número; ele somava, e mostrava −3 onde a conjuração cobrava −2.
- **O catalisador não é modificador da ficha**: ele vale para UMA magia conjurada (p160-161), e o efeito dele é o
  `CatalystEffect` do verbete, que a conjuração lê e gasta (`sheet.Catalyst`). O que mexe no dado ou na CD segue com a
  magia em vigor (`SpellEffect.Catalyst`), e quem rola depois o recebe do `SpellEffect`, sem somá-lo à mão. O corte de custo dele entra pelo
  `SpellAt.CatalystCut`, fora da disputa, porque acumula com as outras reduções.
- **As exceções são do verbete, e o modificador as declara.** "Cumulativo com Mestre em Escola"
  (cajado do poder, p337) é `StacksWith` com o id da outra fonte; "cumulativo com outras reduções de
  custo" (Foco em Magia, p131) é `StacksWithAll`. **O livro não tem exemplo de três reduções juntas, e
  esta é a leitura do dono:** as fontes ligadas somam e contam como UMA redução, que disputa inteira com
  as outras — a dupla de −2 perde para um corte de −3, e as duas saem riscadas —; a que acumula com tudo
  entra por cima da vencedora. A ligação vale nos dois sentidos: o cajado a declara, e o Mestre não a
  repete.
- **O mosaico pergunta só pela tradição** da classe conjuradora de maior nível, e o
  que vale só numa escola, num alcance, num teste ou numa magia não entra nele. A aba Magias pergunta pela
  magia inteira: a CD da linha leva o tomo, e a nota de custo lista o que corta só
  ali e venceu a disputa (`SpellReach.OnlyHere`) — o Foco em Magia sai nela, como o medalhão. O limite tem a decomposição própria
  (`ComputedSheet.PmLimitFor`), com o nível de conjurador, a Magia Ilimitada e o
  ritual.
- **A chave de texto só separa os baldes** (`spellDC:arcana:evocacao`,
  `pmCost:pessoal`): o alvo viaja junto da chave nos efeitos, e ninguém a desmonta.
  O guarda `TestEverySpellModifierReachesARealSpell` prende que todo modificador de
  magia do catálogo alcança uma magia que existe.

> **A ISENÇÃO não é terceira forma do fator — é FLAG.** O anão "não tem o
> deslocamento reduzido por uso de armadura ou excesso de carga" (p20): o
> `displacementBreakdown` lê `DisplacementIgnoresArmor` e
> `DisplacementIgnoresLoad`, e pula a chave `displacement:armor` e a penalidade
> de carga sem tocar em fator (a magia de lentidão vale para o anão). **São duas
> flags porque o livro as vende separadas** (o Fanático, p128, compra só a da
> armadura). Isenção de terreno difícil (Acrobático, p129) é do `PathCost` do
> tabuleiro, e ela pode vir sob o interruptor que a mesa liga ("em terreno
> natural" do Caminho dos Ermos, p63): **a flag ligada pelo interruptor acende
> como a incondicional**. A peça mede a ficha ao entrar no mapa, e o aviso de
> que a ficha mudou a mede de novo (`RemeasureCharacter`). O **tamanho** da peça vem pela mesma medida
> (`SizeOnTheMap`: a montaria, p261, depois a Forma Selvagem, depois a raça), com uma diferença: ela só o segue quando o
> tamanho DA FICHA muda (`BoardToken.SheetSize`), e assim o que o mestre pôs à mão sobrevive ao dano. **Confira na PÁGINA, e não na descrição do catálogo, antes de
> concluir que um poder pede isenção nova**: o corte pode ser da CIRCUNSTÂNCIA,
> que o app não modela.

### Onde a unidade aparece, e onde ela não aparece

| lugar | unidade |
|---|---|
| catálogo (os literais de `domain/catalog/transcript`) | metros |
| `Modifier.Amount` em memória | quadrados |
| `Modifier` no fio (JSON) | metros |
| `ComputedSheet.Displacement` (`json:"displacementSquares"`) | quadrados — e o nome do campo diz |
| `ComputedSheet.FlySquares`, `ClimbSquares`, `SwimSquares` (voo, escalada, natação) | quadrados |
| `ItemEffects.ByTarget["displacement"]` | quadrados, e o nome do alvo é a única pista |
| a tela (crachá da mochila, régua da Mesa) | metros |

**Trocar a unidade de um campo do fio troca o NOME dele**
(`displacementSquares`): calado, todo leitor antigo leria 6 onde lia 9, sem erro.

