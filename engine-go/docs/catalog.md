# Os catálogos

O livro transcrito, as emendas da campanha, a validação de escolha e os auditores. Faz parte do [guia do engine](../CLAUDE.md).

## Catálogos

**As cenas leem o catálogo EMBUTIDO direto** (não há rota que o sirva), **uma
vez, e guardam** (`sync.Once`, como no `race_traits.go`): o livro é compilado no
binário.

**O LIVRO é código Go**, em `domain/catalog/transcript`: cada verbete é um
literal tipado, e é ali que regra transcrita se edita — para o compilador cobrar
a chave errada. Cena, motor e testes leem o mesmo valor; o `catalog.Resource` o
serializa para quem lê JSON (`transcript.ResourceJSON`).

- **A forma dos dados é CANÔNICA** (`transcript.WriteSource`), cobrada pelo
  `TestTheTranscriptIsInCanonicalForm`; depois de editar à mão, `go run
  ./cmd/transcriptfmt`. É o que deixa `cmd/mintuids`, `cmd/bookpages` e
  `cmd/audit/bestiary --aplicar` reescreverem o arquivo sem cirurgia de AST.
- **Comentário dentro de literal não sobrevive à reescrita**: o porquê do
  verbete mora no `modeled`/`unmodeled`, que o `cmd/audit/coverage` e os testes
  do catálogo leem — nenhuma tela os mostra.
- **Tipos (`*_types.go`) e registro (`layout.go`) se escrevem à mão**; recurso
  novo é uma linha no `layout.go`.
- **`Modifier.Amount`, `Item.Price` e `Item.Slots` não distinguem ausente de
  zero.**
- **O gasto de PM no golpe de um encanto mora no `boost` do verbete**, e não nos
  `modifiers`: o que está nele só vale no golpe pago ("uma vez por rodada, quando
  ataca, você pode gastar 2 PM", p335-336). O efeito no acerto que não é condição
  usa o alvo `announcedEffect`, com a fórmula na nota; o guarda das condições
  anunciadas lê os dois lugares. O `againstOneOf` são as opções da escolha que o
  encanto pede (o tipo da Anticriatura), e o `instead` é o que o gasto faz EM VEZ
  do golpe (a bola de fogo da Flamejante): esse não é oferecido na linha de ataque.
- **A escolha feita na COMPRA é um verbete por opção** (decisão do dono): a coleção
  de livros dá +1 numa perícia "definida quando comprada" (p158), e são cinco
  verbetes, "Coleção de livros (Guerra)" e os outros. Escolher é escolher o
  verbete: sem migração, sem campo no item da mochila, e a melhoria Aprimorado
  segue a perícia sozinha. **A escolha do ENCANTO é a exceção** (decisão do
  dono): o tipo da Anticriatura mora no encanto da arma, porque a faixa de d% da
  tabela de sorteio é de um verbete só, e "uma raça de humanoides" abriria um
  verbete por raça.
- **A escolha que se TROCA mora no item, e não no verbete**: a escola do tomo
  hermético (p160), o deus do símbolo sagrado (p157), a magia do Harmonizado
  (p165), que um ritual troca, e a habilidade da arma Harmonizada (p165). O
  modificador a pede pelo `FromChoice`, e o `AsksFor` diz à Mochila qual verbete
  pede o quê. As das duas Harmonizadas são da MELHORIA, gravadas por item e por
  melhoria, porque o tomo harmonizado pede duas.

**O que a CAMPANHA acrescenta não mora no livro**, que é compilado, enquanto a
mesa autora em tempo de execução: a **emenda** vive nas tabelas da campanha e
ACRESCENTA, nunca substitui — ver o [GLOSSARY.md](../../GLOSSARY.md).

**O mundo é um TIPO.** `engine.Catalogs` é o LIVRO e só consulta verbete;
computar ficha pede `engine.Ruleset`, o livro sob as emendas de UMA mesa —
`book.ComputeSheet(…)` não compila. Fora de campanha,
`engine.BookRuleset(book)`, explícito porque elenco, oráculo e fixtures estão
TOMANDO essa decisão. As emendas não viajam no `engine.Character`, onde campanha
e personagem chegariam misturados e a procedência morreria: `rulesetFor`
resolve UMA vez e o resultado viaja em `CharacterDTO.Ruleset` (`json:"-"`); o
lote da mesa (`rulesetsFor`, no `app/character`) consulta uma vez por campanha DISTINTA.

### As espécies de emenda, e por que não são uma lista só

| espécie | tabela | o que muda | escopo |
|---|---|---|---|
| **regra da mesa** | `campaign_rules` | o que soma, o que vale como empunhado, de que deus se escolhem poderes e que parceiro chamado fica sempre presente, quando as condições valem | seletor |
| **melhoria da mesa** | `campaign_improvements` | o que se coloca num item | seletor |

Respondem a perguntas diferentes; uma tabela com `kind` as forçaria a uma forma
só. Toda espécie é escrita pelo mestre, numa tela: a emenda de verbete, a
concessão e o silêncio nasceram no motor sem tela nem comando, e saíram — a
regra da mesa faz o que as duas primeiras faziam. O **seletor** (`engine.Selector`) é `everyone`
ou `character` (id do CLONE na campanha); espécie desconhecida não alcança
ninguém, e **o id ZERO nunca casa** — senão o `Character{}` dos fixtures poria a
emenda de uma mesa no oráculo.

### O endereço de um termo NÃO carrega o valor, e o opt-in do jogador usa o mesmo

`engine.TermID` é `fonte::alvo::escala::condição`, mais categoria e peça
(`From`) só quando existem. Sem valor, tipo de bônus ou prosa (`note`, `label`):
corrigir o livro trocaria o endereço e soltaria o que estava preso a ele. Escala
e condição separam pares reais (anão: `maxPv +2` e `maxPv +1 por nível`). O
`TestEveryCatalogTermHasAUniqueAddress` prende "é único", não "é único hoje";
nele, a raça é UMA fonte (`raceActiveItems` junta tudo num `ActiveItem` com o
`race.ID`), e o benefício de origem repetido em várias origens conta uma vez
(`getOriginBenefit` lê o primeiro que casa).

O opt-in (`character_conditionals`) grava o `TermID`.
**Mudar a forma do endereço é migração**: linha velha não casa, e o situacional
fica desligado para sempre — por isso categoria e peça só entram quando existem.

### JOGADOR NÃO MUDA REGRA — isso é do mestre (decisão do dono)

Vale para toda tela que vier. O jogador alterna o OPT-IN de um condicional que a
ficha já oferece; a regra e a melhoria da mesa são do mestre. **Quem cobra é o
servidor**: POST à mão com interruptor que a tela não oferece é recusado pelo
caso de uso. A lista de PERMITIDOS tem UM dono (`sheet.SituationalGroupsOf`)
— a cena desenha dela, o caso de uso recusa fora dela —, e as posturas ficam de
fora porque custam PM.

### O interruptor de GRUPO tem endereço próprio

Condicionais que dividem uma flag viram UM interruptor, com chave
`engine.FlagGroupID` — não o endereço de um membro, para "metade ligada" não ser
representável. Vale para a POSTURA, o Folião, o terreno do Explorador e a
`marca-da-presa`.


### O interruptor pode desligar sozinho

O `flagOn` declara no `Ends` quando acaba, e o `Catalogs.SwitchesEndingAt` responde a quem gira a vez: `turn`
sai quando a vez passa, e `own-turn` quando ela volta para o dono (p233). Fora de combate não há vez, e o fim
de cena é a rede dos dois. Sem `Ends`, fica ligado até alguém desligar. `Requires` e `Unless` são o "se também
possuir" do livro: o poder levanta uma flag, e o termo pede ou é calado por ela. Eles valem em toda condição, e
não só no `flagOn`: a Flauta Mística é `wielded` e pede a flag `magias-de-bardo`, que o poder Magias do bardo
levanta (p158).

### O catálogo chega ao processo por dois caminhos

O `transcript` compilado sempre existe, e o `book` o lê em Go. O `s.catalogs`
(`book.EngineCatalogs`) é um CAMPO que a bancada troca, e o motor o monta sempre
do livro em Go. **Validação de regra lê o livro compilado**; o `s.catalogs` é do
motor. O `catalog.Resource` serve o mesmo livro em JSON, e só os guardas que o
varrem chave a chave o leem.

### Quem copia o livro usa o tipo do `transcript`

O `book` e o motor copiam o livro do `transcript` para structs próprias, e o campo que a struct não tem some sem
erro. Por isso **onde o leitor só copiaria a struct do `transcript`, ele a usa**: `type DungeonSize =
transcript.DungeonSize`, e o campo novo chega sozinho. Alias de outro pacote não ganha método: o método vira
função no leitor (`book.TrapDamageWritten`), ou vai para o tipo do `transcript` quando implementa uma interface (o
`Covers` do `engine.RollRange`). O comentário que explica um campo mora no campo do `transcript`.

**Quando o tipo do recurso inteiro é o do `transcript`, o `book` lê o valor direto**, sem o JSON:
`book.Hazards()` devolve `transcript.Hazards`. A ida e volta pelo `catalog.Resource` não acrescentava nada e
engolia o erro da decodificação. A fatia é a do livro: quem a ordena ou altera trabalha numa cópia
(`slices.Clone(transcript.Conditions)`, no `Catalogs`). A cópia de NOME diferente é o mesmo caso, e vira alias
(a `book.ThreatRow` é o `transcript.ThreatStatsRow`). E o tipo que só ACRESCENTA o que é derivado embute o do
`transcript` e declara só o derivado: a `book.Expertise` é o `transcript.Expertise` mais as classes que treinam a
perícia, montada em Go a partir do valor do livro.

**A struct própria só existe quando LÊ DIFERENTE**: uma projeção (a `ClassPower` do `book`, que deixa o efeito
para o motor), um tipo com JSON próprio (o `engine.Modifier`, que converte a unidade do `amount`) ou um que cita
um desses. Ela declara cada chave que deixa de fora, com o porquê, e o
`TestNoCatalogReaderDropsAFieldSilently` reprova o campo novo do `transcript` que ela perde até alguém decidir —
ler, ou listar. A chave marcada SEM LEITOR é dado do livro que nenhuma tela mostra, à espera do dono. A projeção
de NOME diferente (o `PowerModifiers`) e a struct anônima escapam do guarda: não se escreve nenhuma das duas
quando o tipo tipado pode carregar o campo. Os poderes de classe são o exemplo: a `book.ClassPower` funde
os poderes de classe do livro uma vez (`resolvedClassPowers`), com os modificadores e os degraus, e os outros leitores derivam
dela.

### Regra que só a TELA sabe é fronteira aberta

Sintoma: a tela tranca e o servidor não. Progressão de círculo (`Spellcasting`
em `transcript.Classes`), melhoria/material × item (`book.Item.TakesImprovements`, no comando
da ficha e na entrega do mestre), o item que só o mestre entrega (`book.Item.MasterOnly`, recusado no
`sheet.Decision.AddCatalogItem`), o teto de quatro melhorias (`book.FitsImprovementCount`) e limite de texto da campanha (`domain/campaign/rules.go`) moram no
servidor; o filtro da tela é só conveniência.

### O rascunho e a cópia

O personagem é do jogador, e a campanha só o vincula: apagar a campanha solta as cópias (`sheet.CampaignLeft`), com o
que viveram na mesa, e cada uma vira um rascunho de quem a joga.

A ficha sem `campaignId` é o **rascunho**, e ele aceita os mesmos gestos da cópia da campanha. O que
muda é a entrada: a cópia nasce inteira, porque dano, efeitos e condições não atravessam o
`cloneCharacterTx`. Tabela nova que pende da ficha ou do item entra no `cloneSteps` ou diz, no
`notCloned`, por que a cópia nasce sem ela: o `TestEveryCharacterTableIsClonedOrSaysWhyNot` reprova a que não
fizer nenhum dos dois.

### A validação de ESCOLHA é do servidor, e é estrita

Vagas de poder (uma por nível a partir do 2º, p33), benefícios de origem,
caminhos e deuses por classe se conferem na gravação, não só no diálogo.

- **`sheet.WithChoicesValid`** roda no funil dos gestos de escolha, na decisão
  da ficha (`domain/sheet/choice_write.go`), e é **estrita**: a escrita deixa a
  ficha VÁLIDA, não só "não piora". Não há ficha de mesa real a
  proteger (decisão do dono).
- **`powerChoices`**: só poder que a ficha tem, opção que o livro oferece, mais
  de uma só no repetível, que ocupa uma vaga por ESCOLHA
  (`sheet.UsedPowerSlots`).
- **O poder treinado** (p277) ocupa a vaga do próximo nível, e não uma de hoje.
  Quem pergunta por vaga ou por caminho pergunta à ficha, pelo
  `sheet.SlotsOfClass` e pelo `sheet.PathsOfClass`, e não ao nível da classe
  pelo `sheet.PowerSlots`, que não vê o treino.
- **No multiclasse, o poder de classe só cabe nas vagas da própria classe**
  (decisão do dono), e o geral e o concedido a mais cabem nas de qualquer uma:
  a recusa é o `powersFitTheirClasses`, e a conta que o Escolher mostra, o
  `sheet.ClassPowerSlots`. No Por nível vale o mesmo: o poder entra num nível da
  classe dele, e um geral que esteja lá cede o lugar (`levelSlots`).
- **Poder concedido além do que a devoção dá** (um ao devoto, dois a clérigo,
  druida e paladino, p96) é poder geral (p124) e ocupa uma vaga
  (`sheet.ExtraGrantedPowers`, somado no `UsedPowerSlots`).
- **Poder GERAL com escolha** (Foco em Perícia, Foco em Arma) passa por
  `book.PowerWithChoice`; a escolha vinda da origem é grátis
  (`sheet.FreePicks`). O poder CONCEDIDO com escolha (o tipo do cadáver do
  Zumbificar, p136) também: a escolha mora sob o id que o `godPowers` guarda,
  se faz no passo Devoção e não ocupa vaga, porque o poder já é da ficha.
- **O poder que a ORIGEM deixa escolher** ("um poder de combate a sua escolha",
  p91) mora no `powerChoices` sob o id do benefício, e quem o confere é o
  `originPicksFit`, e não o `powerPicksFit`: o benefício marcado na origem da
  ficha, um poder só, poder geral do tipo do benefício (`OriginBenefit.PowerPick`).
  O pré-requisito do poder fica escrito na tela e não barra, como no passo dos
  poderes da classe. Desmarcar o benefício leva a escolha junto.
- **Contada por ATRIBUTO** (`countAttribute`, Especialista, p73): sem vaga,
  perícia treinada, até o atributo sem temporários
  (`Ruleset.PermanentAttribute`), mínimo 1. Gesto que mexe no N ou no treino
  (treino, ofício, guardar/vestir/remover item, raça, o valor livre do atributo no
  `SetAttribute`) confere a mudança pelo `sheet.KeepsChosenExpertises`, que a
  aplica numa cópia, antes de decidir.
- **Contada por NÍVEL** (`countLevels`, terrenos do Explorador, p50): repete sem
  vaga; descer de nível confere `sheet.LevelCountedChoicesFit`.
- **Contada por NÚMERO** (`count`, as três escolas das Magias do bardo e do
  druida, p44 e p61): opções distintas, sem vaga, até o número do verbete; quem
  recusa a que passa é o `powerPicksFit`. A escola sai do catálogo de escolas
  (`kind: "school"`), e não do verbete.

### Schema pega FORMA, não número errado

Dado transcrito se protege por **schema**
(`domain/catalog/rules_tables_test.go`), não por `expect` por campo: pega
perícia inexistente, faixa com buraco, devoto de raça inexistente. **Número
errado é schema válido** — contra ele, o auditor:

```
cd engine-go
go run ./cmd/audit/bestiary            # relatório
go run ./cmd/audit/bestiary --aplicar  # escreve as correções
```

### Os auditores do livro

`cmd/audit/<nome>`; o livro (gitignorado) se acha por `T20_BOOK_PDF`, por um
`t20-book.pdf` subindo do diretório ou o do checkout principal numa worktree. A
leitura mora em `infra/bookpdf`, com `\s`/`\w` Unicode (`IsPySpace`) por causa
do espaço não separável. O **portão local roda todos**, pelo
`engine-go/scripts/audit-catalog.sh`, e reprova se um reprovar ou se o livro não
for achado; a CI, que não tem o PDF, roda só o `coverage`. Enquanto mexe num
catálogo, rode só o auditor dele. A correção continua sendo **ato deliberado**: a
ferramenta PROPÕE, e o diff revisado contra o livro decide. É um por seção do sumário, e o que os distingue é a
ÂNCORA — os campos que ligam um pedaço do livro a um verbete:

**Qual auditor mede cada ITEM** se decide num lugar só, o `auditscope.Of`
(`cmd/internal/auditscope`): a página do capítulo 3 primeiro, e no capítulo 8 o
tipo do verbete. Os auditores que escolhem pelo catálogo selecionam por ele, e o
`TestEveryCatalogItemHasTheAuditorThatMeasuresIt` — que roda na suíte, SEM o PDF —
reprova o item que auditor nenhum alcança, pelo nome, também na CI.

| auditor | catálogo | âncora |
|---|---|---|
| `cmd/audit/bestiary` | `transcript.Bestiary` | Defesa + Pontos de Vida |
| `cmd/audit/spells` | `transcript.Spells` | nome + escola, para os aprimoramentos; para a cobertura, os links em negrito do índice (p174-177) **e** o título do verbete (`Tormenta20` a 24pt) |
| `cmd/audit/classes` | `transcript.Classes`, `transcript.ClassPowers` | nome na prosa, ou nível na tabela |
| `cmd/audit/equipment` | `transcript.Items` que o `auditscope.Of` dá a ele: as páginas do capítulo 3 (p138-167), menos o material | nome + preço na tabela, com o nome comparado SEM o qualificador entre parênteses (o catálogo o guarda — "Corda (10 m)" — e a tabela tem o seu); o que é de outro auditor sai contado por irmão, e a soma tem de fechar o catálogo |
| `cmd/audit/races` | `transcript.Races` | linha de atributos, ligada por semântica |
| `cmd/audit/expertises` | `transcript.Expertises` | Tabela 2-1 **e** a linha de estado do verbete |
| `cmd/audit/gods` | `transcript.Gods` | Tabela 1-20 **e** os campos rotulados do verbete |
| `cmd/audit/conditions` | `conditionModifierTable` (Go!) | a HERANÇA que a primeira frase do verbete declara |
| `cmd/audit/origins` | `transcript.Origins`, com a lista do livro remontada dos benefícios | Tabela 1-19 **e** o verbete, que é o título com `Benefícios.` abaixo |
| `cmd/audit/powers` | `transcript.GeneralPowers`, `transcript.TormentaPowers` | a tabela de pré-requisitos **e** a linha `Pré-requisito:` do verbete |
| `cmd/audit/grantedpowers` | `transcript.GrantedPowers` | a coluna "Devoto de X" da Tabela da p127 **e** o rótulo de deus do verbete |
| `cmd/audit/enchants` | `transcript.Items` (`weapon-enchant`, `armor-enchant`) | as Tabelas 8-8 e 8-10 (`d%` + encanto + efeito) **e** o verbete `Nome. Regra` |
| `cmd/audit/materials` | `transcript.Items` (`material`) | a Tabela 3-9, uma MATRIZ de preço, **e** o verbete com as metades `Arma.` / `Armadura e Escudo.` / `Esotérico.` |
| `cmd/audit/objects` | `objectExamplesOfTheBook` + as duas escadas (Go!) | a Tabela 5-4, lida por COORDENADA — a p239 tem duas tabelas lado a lado |
| `cmd/audit/specificitems` | `transcript.Items` (os de `composedOf`) | as Tabelas 8-9 e 8-11 (`d%` + nome + preço), o verbete `Nome. Regra` **e o ITÁLICO dele**, que é a composição do item |
| `cmd/audit/potions` | `transcript.Items` (os de `consumable.spell`) | a Tabela 8-12 (`d%` + a MAGIA + preço), resolvida contra o catálogo de magias — a poção não tem verbete |
| `cmd/audit/accessories` | `transcript.Items` (`apparel` com faixa de `d%`) | as Tabelas 8-13/14/15, com UMA lista alfabética de verbetes para as três |
| `cmd/audit/artifacts` | `transcript.Items` (`artifact`), `transcript.GMTables` (`chaosDeck`) | NENHUMA tabela — a p346 tira o artefato da geração aleatória. O denominador vem do TIPO: o cabeçalho de seção e o corpo têm corpos de letra diferentes, e nas p346-349 não há outra seção |
| `cmd/audit/threatstats` | `transcript.ThreatStats` | a Tabela 7-2 (p323) linha a linha pelas palavras de cada altura, e os pacotes de atributos dos quatro patamares (p322) |
| `cmd/audit/gmtables` | `transcript.DungeonDesign`, `transcript.GMTables` (menos o `chaosDeck`, que é do `artifacts`), `transcript.PartnerTypes` e o `Partner` dos poderes | as Tabelas 6-1 a 6-7 pelas palavras de cada altura (a 6-4 confere a CONTA do `engine.TravelPaceAt`, porque o catálogo só guarda os deslocamentos); o tamanho da masmorra (p263-264) e a Ruína (p269), que são PROSA, pela frase do livro com os números do catálogo dentro. O clima (p267) também é prosa: cada um se confere no parágrafo dele, com o clima cujos efeitos ele traz junto (`Weather.Like`), e a página diz quantos têm penalidade. Cada uma se lê na página que a tela do Improviso cita (`book.RuinPage` e as irmãs), então a citação errada reprova como tabela não achada. Os PARCEIROS (`transcript.PartnerTypes`, p260-262) também são prosa: cada tipo que o livro abre ("<Nome> Um … . Iniciante:") tem de estar no catálogo, que é o denominador; o número de cada bônus constante no trecho do patamar, o limite que o `engine.PartnerLimit` calcula na frase da p260, o patamar de cada poder que dá parceiro, de classe ou geral (a progressão na página dele ou no quadro do Companheiro Animal, p62; o patamar único pelo "parceiro <tipo> <patamar>"), e, dos aprimoramentos dele, o nível de druida que cada um pede e a lista de tipos do Mágico, ou o pré-requisito que nomeia o aprimorado (a Montaria Corajosa). As MONTARIAS da p262 abrem o parágrafo de outro jeito, com o tamanho alinhado à direita, que a ordem de leitura perde: o cabeçalho se acha pela POSIÇÃO das palavras, e os dois sentidos são denominador (todo cabeçalho tem a espécie, toda espécie tem o cabeçalho), com o tamanho, o bônus e o deslocamento ou o voo de cada patamar; a variante menor (`SameAs`) tem de estar citada na seção da espécie de que é cópia. O PARCEIRO ESPECIAL não tem patamar: o poder que o dá tem de dizer, na página dele, que ele é especial ou que não conta no limite, e a espécie do familiar que tem bônus se confere no item dela no quadro da p38 ("• Gato. …"), com o número só onde o livro o escreve |
| `cmd/audit/hazards` | `transcript.Hazards` | a ARMADILHA pela ficha que termina em "ND x." (ND, resistência e CD, Investigação e Ladinagem, os dados do dano, e a marca mágica pelo nome em itálico, com a capitular juntada pela posição); a DOENÇA pelo contágio, pela CD e pelo número de efeitos; o AMBIENTE pelos dados e pelas páginas ("veja a página 267") que a paráfrase cita, que têm de estar na página do verbete; o COMPLEXO pelo nome com o ND, por cada ação com o parêntese do livro (perícia e CD, "CD varia", "varia" ou "nenhum teste") e pelos números da paráfrase, com o denominador das ações e dos ND das p320-321; e o que o Abrir da mesa MONTA — o relógio, o exigido de cada contagem, o efeito no relógio, as faixas, os tamanhos e o "conta dois" (`DoubleBook`) —, cada número pelo trecho do livro que o diz (`Book`), que tem de estar na página e trazer o número, por extenso ou em algarismo. As MARCAS de cada contagem (`Marks`) são decisão do dono, e não do livro: a coerência delas é do `TestEveryComplexCountWritesMarksTheTableKnows` |

**Dois não leem o livro.** O `cmd/audit/coverage` confere raça, classe e origem
contra o MOTOR — quanto vira número, gesto ou nota do mestre. O balde é
DECLARADO (`modeled`/`unmodeled`), a nota cita a issue da fatia que a resolve,
`--destino` agrupa por ela, e verbete sem efeito nem `unmodeled` reprova (sem
guarda em Go, por decisão do dono: quem cobra é o portão). No poder de classe, o que conta como efeito é
o `ClassPower.HasEngineEffect`, ao lado do tipo: o modificador e os campos que o
motor lê sem modificador. Essa lista TEM guarda — o
`TestEveryClassPowerFieldSaysWhetherItIsAnEngineEffect` obriga campo novo do tipo
a dizer de que lado fica. O gesto se liga ao verbete como a ficha o
liga (`book.ActivationOf`: pelo id, ou pelo nome sem o degrau, preferindo a
ativação da mesma classe — a regra única do dono mora em
`domain/book/activation_owner.go`), porque cada catálogo grafa o id do seu jeito;
juntar só pelo id contava o gesto de raça como só nota. O `cmd/audit/pointers` lista arquivos
citados em comentário de teste que sumiram — candidatos, não veredito.

### O que vale para todo auditor

- **Divergência sai com código diferente de zero.** Auditor que imprime a falha e
  termina com sucesso aprova qualquer coisa no portão. Auditor novo prova isso com
  um valor trocado de propósito no catálogo. O verbete que SOME não é dele: é do
  `TestNoUidEverChanges`.
- **A âncora é o trabalho; o resto é regex.** Só bloco contíguo e completo cujas
  âncoras batam com o catálogo; o que não se liga REPROVA com nome.
- **Coordenada, nunca `pdftotext -layout`**, que junta colunas vizinhas. Quando
  o `<line>` junta título, estado e coluna vizinha, leia por PALAVRA
  (`Book.Words`).
- **As faixas `d%` ladrilham o intervalo**: a soma se afirma antes das parcelas
  (`bookpdf.RangesThatDontClose`).
- **Duas âncoras se conferem entre si ANTES do catálogo**: leitura errada vira
  discordância nomeada, não tabela plausível.
- **O que o motor NÃO aplica sai com denominador, não como lista de proibidos.**
  Todo encanto tem modificador ou diz por que não, nunca os dois (motivo ao lado
  de modificador envelheceu) — cobra o
  `TestEveryEnchantEitherAppliesOrSaysWhyNot`. Nos materiais,
  `modeled`/`unmodeled` são PERMITIDOS por METADE do verbete, e a união dá
  exatamente as partes dele.
- **Medidor de prosa recorta onde a prosa acaba** e imprime a cobertura mínima;
  sem o recorte, outro assunto infla a medida.
- **A DIREÇÃO da medida é do TERRENO**: catálogo EQUIVALENTE pergunta "a regra
  do livro está aqui?"; catálogo que RESUME, "tudo o que ele afirma está na
  página?" — para números, perícias e palavras (`bookpdf.Coverage`). O veredito
  é humano, e as duas saem lado a lado.
- **Filtro de lixo é um só**: `WithoutJunk` (marca d'água, número de página,
  cabeçalho de capítulo).

### A FRONTEIRA JSON do `Modifier`

O `amount` do catálogo está na unidade do LIVRO e o motor guarda deslocamento em
quadrados — é a razão de `MarshalJSON`/`UnmarshalJSON`. **Na leitura o tipo é
EMBUTIDO** (alias local, sem método e sem recursão) e só o `amount` se
redeclara, porque o campo menos profundo vence o embutido: campo novo atravessa
sozinho. **Na escrita os campos ficam à mão**, porque o oráculo compara byte a
byte e embutir jogaria o `amount` para o fim; cobra o
`TestEveryModifierFieldSurvivesTheCatalogJSON`, por reflexão sobre o TIPO. Teste
que monta o `Modifier` em Go não atravessa essa fronteira.

**O motor lê o livro em Go, e a conversão dessa porta é o
`modifierFromBook`.** Cada recurso que ele lê tem um leitor no `engine`, num
arquivo `book_<recurso>.go`.
O JSON continua sendo o ORÁCULO: o `TestEveryBookModifierConvertsLikeItsJSON`
cobra que as duas portas dão o mesmo modificador em todo verbete do livro, e o
`TestEveryResourceTheEngineReadsInGoMatchesItsJSON` compara o recurso inteiro
com o que o JSON daria e acusa o campo que o leitor esqueceu. Por isso os tipos de
catálogo do motor guardam as tags JSON e o `orderedInts` guarda o
`UnmarshalJSON`, mesmo sem nenhum recurso chegar ao motor por JSON: eles servem
ao oráculo e ao `TestNoCatalogReaderDropsAFieldSilently`, que casa as structs
pelas chaves. O JSON do `Modifier` não sai por outro motivo: é a forma que o
banco grava e relê (`active_effects`).

**O `book` também lê o livro em Go, e não importa mais o `catalog`.** Cada
leitor mora num arquivo `transcript_<recurso>.go` do `book`, e o que o motor
também converte — o modificador, o alvo, a composição e o aprimoramento do
item, o gasto de PM no golpe — passa pela mesma porta exportada do motor. O
oráculo dele é o `TestEveryResourceTheBookReadsInGoMatchesItsJSON`, e os dois
oráculos apontam o verbete que difere pelo `transcript.FirstDifference`. Os
poderes de classe têm oráculo à parte, o
`TestTheClassPowersResolvedInGoMatchTheJSONResolution`: o book os FUNDE, a
concessão sobre o verbete que ela aponta, e o oráculo compara a lista fundida
com a mesma fusão feita chave a chave sobre o JSON.

### A LEITURA de tabela e de verbete mora no `bookpdf`

`Book.LootRows`, `RangesThatDontClose` e `Book.EntriesByName` guardam as
armadilhas comuns: linha montada pelo Y, última linha colapsada num `<line>`,
`d%` alinhado à direita (o x é faixa), margem que muda entre página par e ímpar.
**Leitura que um segundo auditor copiaria vira função do `bookpdf`**, e o
refactor se prova com o relatório BYTE A BYTE igual — número que muda é
indistinguível de correção.

### O ITÁLICO é dado, e ler estilo pede outro leitor

O `-bbox` do `pdftotext` **não marca estilo**; o `pdftohtml -xml` marca, noutra
régua. O `Book.Italics` converte pela razão entre as alturas da MESMA página e
devolve na coordenada do resto do módulo; sem ele, comparam-se réguas
diferentes.

### E o buraco INVERSO: o valor existe, mas não se confere que ele APONTA

No `cmd/seed/seed-data.json`, raça, origem, classe, deus, poder concedido,
tamanho, magia e item passam por lookup (`cmd/seed/catalog_refs.go`). **Seed que
mente não quebra**: id de arma errado dá ficha sem a arma, abrindo normal — e o
e2e passa a medir o ambiente. Todo validador de referência:

- **sugere o VIZINHO**, com teto de um terço do comprimento: sugestão errada é
  seguida;
- **junta TUDO antes de falhar**, para cinco ids errados não pedirem cinco
  rodadas;
- **afirma o próprio DENOMINADOR**: o catálogo carrega em `sync.Once` e engole
  erro: com a carga quebrada toda lista vem vazia e todo nome seria acusado.
  Lista vazia é falha de carga, e a mensagem diz isso;
- **trata CHAVE de objeto como referência** (a chave do `classChoices` é nome de
  classe) — o `TestEveryCreateFieldOfTheSeedIsClassified` obriga a classificar
  campo por campo.

