# A infraestrutura

SQLite, sqlc, HTTP, compressão, tempo real, barramento e ambientes. Faz parte do [guia do engine](../CLAUDE.md).

## Ambientes

`LoadConfig` lê `.env.<APP_ENV>` deste diretório, mas **o processo vence o
arquivo**. O `.env.development` é versionado; o `.env.production` não, e o molde
dele é o `.env.production.example`. **Configuração nova entra em
`infra/config/config.go` e nos dois versionados** — default só no Go ninguém
descobre — **e, se puder derrubar produção em silêncio** (chave de assinatura,
origem liberada), **em `Config.Validate`**, que roda antes de escutar.

## O sqlc trunca SQL por causa de comentário acentuado

**Comentário em `infra/db/query.sql` e nas migrações é ASCII.** O sqlc mede a
query em bytes e o comentário em runas: cada acento corta, em silêncio, um
caractere do SQL gerado, e o truncado pode compilar.

## O sqlc não enxerga `ALTER TABLE ADD COLUMN` de outro arquivo

No sqlc **v1.31.1**, coluna de `ALTER TABLE … ADD COLUMN` num arquivo de
migração NOVO não entra no catálogo: a *query* que a cita falha com
`column "x" does not exist`, e o modelo gerado ganha o campo mesmo assim — **só
escrever a consulta prova.** No arquivo do `CREATE TABLE`, o `ALTER` funciona;
comentário e seção `Down` não mudam nada.

- **Coluna nova → tabela nova**, e "não tem" passa a ser dito pelo schema, não
  por convenção sobre valor vazio.
- **Trocar a chave primária também não passa**: o rebuild do SQLite usa
  `RENAME TO`, e o `RENAME` some do catálogo. Crie a tabela NOVA com outro
  nome, copie, derrube a velha.
- **`DROP COLUMN` só em minúsculas**: `hpMax` (a grafia do `CREATE`) falha com
  `column "hpMax" … does not exist`; `hpmax` passa, e o gerador acusa as queries
  que ainda citam a coluna.
- **Derrubar tabela é seguro para o boot**: o guarda de schema lê o `DROP`.

## As consultas saem preparadas no processo de verdade

O sqlc gera o `Prepare` (`emit_prepared_queries`), e o `cmd/api` sobe pelo
`api.NewPreparedServer`: o SQLite compila cada consulta uma vez, e não a cada
chamada. Os testes e a cópia de um backup montam pelo `api.NewServer`, sem
preparar, porque preparar todas custa milissegundos por servidor e a suíte
monta um servidor por caso. Quem garante que nenhuma consulta quebra a subida
é o `TestEveryQueryPreparesAgainstTheMigratedSchema`; o e2e sobe o `cmd/api`.

## O que o servidor RENDERIZA sai comprimido na hora

Cena renderizada só existe na requisição, o `net/http` não comprime sozinho, e
todo comando da ficha redesenha a cena INTEIRA — caro em dados móveis.
- **`gzip;q=0` é RECUSA**, que um `strings.Contains` leria como aceitação: daí
  o `httpio.AcceptsEncoding`.
- **Quem comprime é o `httpio.Gzip`, primeiro `Use` do `WebRouter`**, e não o
  `cmd`, para o teste do roteador ver o que o navegador recebe. Decide pelo
  `Content-Type` do handler e pula o que já tem `Content-Encoding`.
- **É o ÚNICO compressor, e só gzip**, também no fluxo ao vivo da Mesa: o
  brotli do SDK do Datastar seria um segundo lugar onde o SSE fica preso num
  buffer. Prende o `TestTheTableStreamCompresses`.

**A armadilha mora no SSE, e não deixa erro.** Todo comando do Datastar
responde `text/event-stream`, então pular SSE pularia tudo. **O `Flush` esvazia
o gzip ANTES de quem está embaixo** — senão o quadro fica no `gzip.Writer` e o
fluxo ao vivo para, sem log (`TestTheLiveStreamCrossesTheGzip`). **E o envelope
decide no `Flush` também**: o `datastar-go` chama `Flush()` para mandar os
cabeçalhos antes do primeiro remendo, e quem decide só no `Write` manda
cabeçalho sem `Content-Encoding` e corpo comprimido
(`TestAFlushBeforeTheWriteAlreadyDecidesTheEnvelope`). **Em todo middleware
daqui, quem esvazia compromete os cabeçalhos, e o teste esvazia na ordem da
biblioteca.** O envelope expõe `Unwrap() http.ResponseWriter`: sem ele,
`SetWriteDeadline` ou `Hijack` vindos de cima (via `http.ResponseController`)
respondem `ErrNotSupported`, e quem chamou conclui que não há fluxo.

## Todo 5xx deixa uma linha no log

**O `httpio.LogServerErrors` é o segundo `Use` do `WebRouter`**, dentro do gzip
para ler o corpo legível. Ele registra método, rota, status, milissegundos e o
começo do corpo de toda resposta 5xx, inclusive a do `Recoverer`. Ele repassa
`Flush` e `Unwrap` pela mesma razão do envelope do gzip.

**Quem responde 500 com frase genérica ANEXA a causa**: `httpio.WriteServerError`
na API JSON, `httpio.RecordCause(w, err)` antes do `ui.NoticeInternal` nas
cenas. Sem o anexo, a linha diz que falhou e não por quê. A causa vai para o
log e nunca para a resposta. Numa resposta 4xx ela é ignorada, então quem chama
um mapeador de status pode anexar sempre. Prende o
`TestACampaignThatFailsToOpenLogsTheCause`.

O tempo na linha é o que separa uma consulta quebrada de uma espera pela trava
de escrita: um 500 em 5000 ms é o `busy_timeout` inteiro (ver a seção da trava,
abaixo).

## O `synchronous` do SQLite é `NORMAL`

**O banco abre com `synchronous=NORMAL`**: o `FULL` padrão faz `fsync` a cada
commit, mais de cem milissegundos POR TOQUE num prato girante. Na queda de
energia perdem-se commits não sincronizados, mas o WAL garante que o banco NÃO
corrompe — o que separa `NORMAL` de `OFF`, que é só do banco de teste.

## O app fala HTTP, sem nada na frente

HTTP puro, sem TLS, contêiner nem proxy — decisão do dono: nginx com HTTPS e
compose custavam mais do que compravam. **`COOKIE_SECURE` fica DESLIGADO**: em
HTTP o navegador descarta cookie `Secure` e o login não conclui, sem erro. O
preço é o app não INSTALAR no telefone — ver o README.

## O boot confere o SCHEMA, não o `goose_db_version`

A migração pode CONSTAR aplicada sem a tabela existir, e o servidor subiria
gravando no vazio. **O `db.Open` roda `assertSchema` DEPOIS de migrar e recusa
subir**, nomeando as tabelas que faltam. As esperadas saem das migrações
embutidas, nunca da mão, lendo `CREATE TABLE` e `DROP TABLE` da seção `Up` na
ordem dos arquivos (sem o `DROP`, uma derrubada legítima viraria "falta a
tabela"). Banco alterado por fora (`goose down` parcial, backup antigo
restaurado) **não sobe**, de propósito.

## Transação pega a trava no BEGIN (`_txlock=immediate`)

**A conexão abre com `_txlock=immediate`**, e não `DEFERRED`: sem ele o
segundo escritor leva 500 (o SQLite recusa escrita sobre snapshot mudado), com
ele espera. Custo: os escritores serializam, a leitura segue livre (WAL), e o
`busy_timeout(5000)` cobre a espera.

**A transação só grava** ([ADR 0014](../../adr/0014-a-transacao-so-grava.md)):
a trava, a validação e a decisão são lidas antes do `BEGIN`, e a corrida que
importa se fecha NA ESCRITA, por um índice único ou por uma escrita condicional
que devolve as linhas afetadas. Zero linhas é a recusa. Reler dentro da
transação seguraria a trava de escrita pelo tempo da leitura.

**A gravação confere a posição vista** ([ADR 0015](../../adr/0015-a-gravacao-confere-a-posicao-vista.md)):
o `Recorder.Record` recebe o estado sobre o qual o comando decidiu, e recusa
com `journal.ErrTimelineMoved` se a linha do tempo andou desde a posição que
ele viu. O comando que decidiu fora da transação refaz e decide de novo
(`journal.RetryWhenTimelineMoved`; na campanha, pelo `decideOnCampaign`, e na
ficha, pelo `decideOnSheet`). O
fato que não depende do que a dona tem se grava pela `RecordWithoutReading`.
O comando que decide sobre a dona e não grava fato nela — apagar a campanha,
abrir sessão — confere a posição pelo `Recorder.ConfirmUnmoved` antes de
escrever.

## Dois pools: a escrita só dentro do comando, a leitura num `query_only`

O banco abre em dois pools sobre o mesmo arquivo (`db.OpenPools`): o de
escrita, por onde passa a transação de cada comando, e o de leitura, com
`query_only`, em que o SQLite recusa a gravação. A decisão é dos ADRs
[0002](../../adr/0002-comando-numa-transacao-publica-evento-depois-do-commit.md)
e [0003](../../adr/0003-leitura-num-pool-so-de-leitura.md).

- **Fora de comando, o `GestureTx` dá o pool de leitura.** Gravar por ele é
  `attempt to write a readonly database`, e não autocommit. Caso de uso que
  grava abre o `Do`.
- **O que ainda grava fora de comando pede o `QueriesOutsideCommand` ou o
  `ConnOutsideCommand`**, que gravam em autocommit pelo pool de escrita. É
  dívida, e o `TestNoWriteOutsideACommandOutgrowsItsBaseline` guarda a linha
  de base, que só encolhe.
- **A consulta preparada pertence ao pool em que nasceu**: o
  `NewPreparedServer` prepara as consultas uma vez em cada pool.
- **A bancada monta a ficha pelo pool de escrita** (`fixtureWrites`, no
  `serve/api`), e a campanha pelos comandos dela, como a tela (abaixo, na
  linha do tempo da campanha).

## Timeouts, encerramento e backup

- **Nenhum `WriteTimeout`, de propósito** (há `ReadHeaderTimeout` de 5s e
  `IdleTimeout` de 120s): ele mataria o fluxo SSE e download grande em rede
  ruim. Nenhum teste prende a ausência; confira o comentário em
  `cmd/api/main.go` antes de "consertar".
- **Sinal encerra com ordem** (`signal.NotifyContext` + `Shutdown`, 10s): defer
  não roda em morte por sinal, e um `VACUUM INTO` morreria pela metade.
- **Os fluxos ao vivo ABORTAM ao encerrar**, o da mesa e o da ficha solta (`CloseLiveStreams`, `panic(http.ErrAbortHandler)`):
  sem isso, uma conexão aberta prende o `Shutdown` até o prazo. E não pode ser `return`:
  fechar limpo é resposta completa para o Datastar, que não reconecta, e a mesa fica parada
  sem erro nenhum. Medido no navegador.
- **Corpo de requisição tem teto de 1 MB** no `httpio.DecodeJSON`, com 413
  próprio, e não "JSON inválido".
- O backup automático (`BACKUP_EVERY`, `BACKUP_KEEP`) usa o `VACUUM INTO` do
  manual e poda os mais antigos; zero desliga. A poda só alcança o que a
  listagem reconhece como backup.

## O backup aberto é um app inteiro, e só leitura em duas travas

O Abrir da lista do /admin monta um `*Server` NOVO sobre uma cópia do backup
(`db.OpenReadOnlyCopy`: copia, migra se for de antes do esquema, reabre com
`mode=ro` e `query_only`). O arquivo guardado nunca é aberto, e a cópia some no
Sair e no encerramento. O desvio (`backupViews.route`, primeiro middleware do
`WebRouter`) leva ao app do backup o pedido que traz o cookie `t20_backup` — só
de quem ADMINISTRA, conferido no banco de produção — e deixa na produção o que
`servedByTheLiveApp` lista.

- **O que garante "nada se grava" são DUAS travas, e nenhuma é a tela**: o
  desvio recusa todo pedido que não é `GET`/`HEAD` antes de qualquer cena, e o
  banco recusa a escrita. A primeira também fecha o login sobre o backup, que
  emitiria um JWT válido na produção: a chave é a mesma.
- **Rota `GET` que grava falha sobre o backup**, com o erro do SQLite e não com
  a recusa. Escrita é `POST`/`DELETE`; um `GET` novo que grave é defeito aqui
  antes de ser em qualquer outro lugar.
- **Rota nova que tem de ficar na produção** com um backup aberto — de onde se
  abre e se sai, ou o que só grava cookie — entra no `servedByTheLiveApp`.
- Um app por backup, e não o banco trocado por pedido: a memória da Mesa, a
  presença e o barramento são do servidor, e se misturariam com os de agora.

## O tempo real é SSE: a mutação sobe por requisição, o estado desce pelo fluxo

**Bidirecional não é requisito, é hábito**: o que sobe é MUTAÇÃO, uma
requisição; o que desce é um `text/event-stream` aberto. Vale para o próximo
canal. A Mesa tem fluxo PRÓPRIO (`/campanhas/{campanha}/sessoes/{sessao}/fluxo`, em
`serve/web/table/stream.go`) que assina o `events.Bus`; os comandos são rotas da
CENA. **O comando responde só os SINAIS** — a recusa e os que limpam o formulário
(`respondGm`) —, e quem entrega a cena, inclusive a quem clicou, é o fluxo: a
Mesa inteira na resposta desenhava cada gesto duas vezes. O gesto depende do
fluxo de pé, e a reconexão traz a Mesa de agora. A ficha solta tem o dela
(`/personagens/{id}/ao-vivo`, em `serve/web/sheetui/live.go`), que só avisa a
versão nova da ficha. Ele passa pelo `requirePage`, que lê a sessão do COOKIE — sem token na
query string. A queda do cliente vem do `r.Context()` cancelado, não de batida.

**Nenhum estado vive só no fio. Campo que outro arquivo precisa preencher para
o recurso existir é recurso que nasce desligado**: o `go test ./...` não acusa, só o e2e de dois clientes.

## A imagem enviada é uma linha do banco, e o endereço dela é o conteúdo

`pictures` guarda os bytes pelo SHA-256 deles, e `GET /imagens/{id}` os serve a quem
entrou, com cache para sempre: trocar a imagem troca o endereço. Quem confere o formato,
pelos bytes e não pelo que o navegador declarou, é o `picture.Check`; o recorte e a redução dela
são da ilha `lib/picture-crop.ts`. O porquê está no
[ADR 0020](../../adr/0020-a-imagem-enviada-mora-no-banco.md).

O comando que usa uma imagem a guarda com `pictures.Keep`, na transação dele, e apaga com
`pictures.DropUnused` as que ninguém mostra mais. Tabela nova que mostre imagem entra na
consulta dessa limpeza.

**A imagem que o mestre envia é da conta dele** (`account_pictures`, `Commands.KeepPicture` do
`app/accounts`), e o tabuleiro cita só o id, no JSON do estado: não há chave estrangeira. Quem a
reduz é a ilha `lib/picture-upload.ts`. O porquê está no
[ADR 0021](../../adr/0021-as-imagens-do-mestre-sao-da-conta.md).

**Quem apaga uma imagem da conta é o `library.Shelf`** (`app/library`): ele diz antes em que
tabuleiros e lugares ela aparece, e a tira deles antes de tirá-la da conta. Os bytes ficam
enquanto um tabuleiro ou um lugar de qualquer mestre citar o id.

**O boneco é uma imagem com altura** (ver GLOSSARY). A do personagem é o fato `piece-picture-set`, com uma
imagem só da peça em `character_piece_pictures`; a da conta é a linha em `account_dolls`, e quem avisa as
mesas que a mostram é o `Shelf.Stand`, porque nenhum tabuleiro ganha fato. Quem tira a margem
transparente e percebe o fundo é a ilha `lib/doll.ts`. O porquê está no
[ADR 0024](../../adr/0024-a-altura-do-boneco-e-uma-posicao-na-faixa.md).

**As imagens que o app traz não estão no banco**: silhuetas, figuras e texturas são arquivos
estáticos, com o catálogo em `domain/library` e em `board.PlaceGrounds`. O porquê, e a regra da imagem
que sai do nome, está no [ADR 0023](../../adr/0023-as-imagens-prontas-moram-no-binario.md).

**Figura nova** é uma linha na lista da coleção dela, com autor e licença, e o arquivo em
`static/library/<coleção>/`: WebP sem margem vazia, com a miniatura de mesmo nome em `small/` quando
ela não é um objeto solto. Coleção nova entra em `library.Collections`. As licenças estão no
[ADR 0025](../../adr/0025-as-figuras-prontas-e-suas-licencas.md).

**O que se guarda é WebP**: o comando recebe a imagem pelo `pictures.Accept`, que converte o que
chegou em outro formato. As da conta ganham versões mais estreitas, feitas fora do pedido pelo
`pictures.Versions`, e `GET /imagens/{id}?largura=` serve uma delas, ou leva à original quando
ela não existe. Na tela, imagem grande leva `srcset` e `sizes`, e miniatura pede a versão pelo
`routes.PictureVersion`. O porquê está no
[ADR 0022](../../adr/0022-versoes-da-imagem-em-webp-feitas-por-um-trabalho.md).

## O barramento de eventos: o que acontece na mesa é TIPADO

O `events.Bus` entrega, dentro do processo, O QUÊ mudou numa mesa, não só QUE
mudou. **O evento não é o fato**: ele acorda quem está olhando e carrega só
ids, e o que fica gravado é o fato do diário (ver a seção seguinte). As regras
são conta (`sheet → números`, com o oráculo como rede); o `engine/` fica fora.

- **Nomear o evento é obrigação de COMPILAÇÃO**: o `record` e o
  `DecideWith` da sessão recebem o evento por parâmetro. O gesto que só mexe no
  mapa publica sempre o `BoardChanged`.
- **Publicar acontece DEPOIS do commit** (`journal.Publish`), senão quem
  acorda para ler espera o escritor, ou vê o estado velho.
- **A fila cheia DESCARTA e CONTA** (`queueSize`, `Subscription.Dropped`):
  evento tipado não colapsa como um "mudou". O evento é a notícia; a verdade
  está no store.
- **`events/` não importa NADA do projeto** (`TestVocabularyImportsNothing`):
  está nos permitidos do `domain/live` e do `domain/board`, e importar a ficha
  ali daria a ficha aos dois com o guarda de lá verde.

- **Toda gravação que a Mesa MOSTRA publica o evento do alvo dela** — a ficha
  (`OfCharacter`), a sessão (`OfSession`) ou a campanha (`OfCampaign`, para as
  regras, as melhorias, os lugares e o elenco). O fluxo da Mesa escuta os três
  (`readerInterests`), e a gravação sem evento deixa a tela de todo mundo
  parada, sem erro. **Quem cobra é o `TestEveryWriteTheTableShowsPublishesItsEvent`**:
  na bancada, o gancho de escrita do SQLite (`db.OpenObserved`) anota cada linha
  gravada num pedido, e o pedido que gravou sem o evento do alvo reprova a suíte
  com a rota e a tabela. A janela abre em TODO pedido aos dois roteadores
  (`Server.watchRequests`, que só a bancada preenche), e não num helper: o teste
  que chama o roteador por fora também é vigiado. Ele conta a linha só quando a
  transação dela faz commit: o gesto que grava e desfaz não mudou nada. E não
  julga a janela que se sobrepôs a outro pedido no mesmo servidor: ali a
  gravação e o evento não dizem de quem são. A linha
  de base (`serve/api/testdata/write_watch_baseline.txt`) é a DÍVIDA, e só
  encolhe: par novo reprova, e par que deixou de violar também, para sair dela.
  **O gancho é o detector, nunca o despertador**: o vocabulário continua por
  ATO. E gesto novo pede teste, porque rota que nenhum teste exercita não é
  medida.
- **O que muda só em MEMÓRIA também publica**, porque **não há relógio**: o
  fluxo só redesenha no evento, e o que muda sem publicar fica parado na tela
  dos outros. A presença publica no próprio fluxo, ao abrir e ao fechar; a tela
  da mesa (`tableDisplays`), um evento por ato; o herói que senta pelo convite,
  o `MemberSeated`. A lente, a aba escolhida e o puxão só mudam por comando da
  Mesa, e o piso dele os cobre. Quem cobra é o `table_memory_events_test.go`,
  com prazo de 400ms e fluxo de verdade.
- **A assinatura ACOMPANHA a view** (`streamSubscription.follow`): os
  interesses saem do Grupo e da fila, que mudam com a Mesa aberta. A nova
  assinatura entra antes de a velha sair, e o evento que ficou na fila da velha
  faz o fluxo redesenhar de novo.
- **Os pisos, por gateway**: o comando da Mesa publica `SessionChanged` (no
  `respondGm`), como o da ficha publica `CharacterChanged` (o próprio
  comando, no `recordedOnSheet`); as fichas que um
  comando da Mesa muda avisam quando se gravam (`OpenSheets.Record`), DEPOIS do
  commit (`journal.AfterCommit`). Os atos próprios continuam; o piso é o que cobre
  o gesto esquecido.
- **O PV e o PM de quem tem ficha moram só na ficha.** A linha da fila não os
  guarda (`LeaveVitalsToTheSheets`), e o `LoadView` os lê da ficha a cada
  desenho, numa cópia (`RefreshCharacterVitals`). Quem decide pergunta às
  fichas do gesto, e nunca à linha. O NPC não tem ficha, e a linha é o
  registro dele.
- **Escutar TUDO é só da bancada** (`events.EverythingForTests`);
  `TestNoProductionCodeListensToEverything` o recusa fora de `_test.go`.

A PORTA não serve aqui: ela só casa com tipos do consumidor, um vocabulário por
contexto. O que legitima o compartilhamento é ser *shared kernel* — pequeno,
sem dependências, de todos porque não é de ninguém.

## O diário: a sessão e cada aba do tabuleiro têm a sua linha do tempo

Os termos são do [GLOSSARY.md](../../GLOSSARY.md): **diário**, **fato**,
**linha do tempo**, **gênese** e **projeção**.

- **Uma ação, um commit.** O gesto abre UMA transação, que viaja no
  contexto. Quem a abre é o `journal.GestureTx`, um valor só, montado no
  servidor com os dois pools e injetado em todo caso de uso que grava, no
  lugar do par banco + caderno: o `Do` abre o gesto (ou reusa o aberto), e o
  `Queries` e o `Conn` dão o caderno e a conexão dele, ou os do pool de
  leitura fora de comando (ver "Dois pools"). A ficha, a sessão, o tabuleiro
  e a campanha o reusam.
  Quem desenha o gesto é o caso de uso, que abre o próprio, na Mesa e na ficha
  (`sheetUseCase`). A borda não abre transação nenhuma (o
  `TestNoPresentationLayerOpensATransaction` reprova a primeira), e por isso a
  rota chama UM caso de uso que grava: em vários commits, a ação que tropeça no
  meio deixaria a ficha gravada e a sessão no estado de antes.
  - O gesto de dentro é tudo-ou-nada por um `SAVEPOINT`: o erro dele desfaz só
    o que ele gravou, e o de fora decide o resto.
  - O aviso sai DEPOIS do commit (`journal.AfterCommit`, `journal.Publish`):
    quem acorda relê o banco por outra conexão, que antes do commit vê o
    estado velho. O aviso do gesto desfeito não sai.
  - Não há trava em memória: a transação toma o escritor do SQLite ao abrir,
    e é ela que põe um gesto atrás do outro. Uma trava por cima, tomada na
    ordem errada, faria dois gestos se esperarem até o `busy_timeout`.
- **A projeção só se escreve junto com o fato que a explica, no mesmo
  commit.** Todo gesto da sessão passa pelo `SessionSnapshots.Record`, dentro
  do gesto da Mesa (`Store.DecideWith`), que grava as duas coisas. Gesto que
  não mudou nada não grava nada.
- **O gesto da sessão decide sobre a sessão REFEITA, fora da transação**
  (`Store.DecideWith`): o `decide` diz os fatos, e se outro gesto gravou na sessão
  antes de a transação abrir, ele decide de novo. Por isso o `decide` só decide:
  o dado é rolado antes dele. O gesto que muda fichas as recebe abertas (as
  fichas do gesto, `character.OpenSheets`), decide sobre elas, e a transação
  grava as fichas e a sessão num commit só. O que o gesto muda FORA delas (as
  abas do tabuleiro, o bloco copiado no elenco) se decide junto e entra como
  `Beside`, no mesmo commit. O
  `TestNoSessionGestureReadsInsideItsTransaction` guarda a regra. O gesto da
  FICHA que mexe na mesa faz o caminho inverso: a sessão decide a cobrança da vez
  e a rolagem JUNTAS, numa gravação por mesa (`Store.SettleOnTheTables`), e o
  comando da ficha a corre na transação dele. Uma gravação por decisão acharia
  a sessão já mudada pela anterior.
- **O fato carrega o RESULTADO**, e o `applyTo` só atribui. A regra roda uma
  vez, no gesto: refazer a linha do tempo não a chama, e mudar a regra amanhã
  não reescreve o passado.
  - **A regra DECIDE o fato**, com nome de jogo (a fila, com o id sorteado e o
    rótulo numerado; a cena; a vez; o golpe e o que o cancelamento devolve; os
    vitais, com o valor a que a linha chegou): ela confere e devolve a LISTA de
    fatos, sem mudar o estado, e o `Store` a passa direto ao `record`. Toda regra tem essa
    forma: a lista vazia é "não há o que decidir" (fora de cena o Até Acertar
    não conta), e a de dois fatos é o gesto que diz duas coisas (começar a cena
    com outra aberta encerra a aberta antes). O fato que a regra decide está
    no comentário dela, e não na assinatura. O gesto de VÁRIOS passos (passar
    a vez: o fim da vez, o avanço, o primeiro turno, o enjoado, a manutenção,
    o sangramento) decide numa cópia (`draftDecisions`): cada passo lê o que
    os anteriores decidiram, e o `Record` aplica a lista de novo no estado de
    verdade. A conta que é do motor (o que sobra do turno depois de um gasto)
    a camada de aplicação faz, e passa o resultado à regra. O `applyTo` é o único
    lugar que muda o estado, no gesto e ao refazer, e por isso os dois não
    têm como divergir.
- **Cada aba do tabuleiro tem a sua linha do tempo**, com a sessão como dona.
  Abrir a aba grava a gênese; cada gesto grava o `BoardResult`, com as peças mudadas; fechar
  grava o `board-closed`, que encerra a linha. A porta é o `BoardSnapshots`.
- **O gesto do tabuleiro decide sobre a aba REFEITA, fora da transação**
  (`boards.Store.decide`), e a gravação confere que ela não andou. O que só mexe
  no mapa é do `boards.Store`; o que também muda a fila, ou decide olhando para
  ela (de quem é a vez, quem está nela), é do `boards.Gestures` e passa pelo
  `DecideWith`, que confere a posição dos dois. A linha do tempo da aba se nomeia
  só pelo id dela: quem diz que a aba é desta mesa é a lista da sessão, que o
  gesto lê antes de refazer. O `TestNoBoardGestureReadsInsideItsTransaction`
  guarda a regra.
- **Cada personagem tem a sua linha do tempo**, com ele como dono
  (`journal.CharacterTimeline`). O fato da ficha nasce do GESTO, com o nome
  do jogo (a condição marcada, a forma selvagem desfeita, o dano como ficou), e as tabelas são a
  projeção dele; ele não se tira das linhas que o gesto gravou (o porquê está
  no APRENDIZADOS.md). A gênese é a ficha inteira, linha a linha, lida das
  tabelas pela transação do gesto (`db.SheetRows.Rows`), e o fato da
  ficha só se grava DENTRO de um gesto: fora dele, o `character.RecordDecision` recusa,
  e o `TestNoRouteRecordsASheetFactOutsideAGesture` acusa pelo grafo de
  chamadas a rota que chegaria lá sem gesto.
  Os fatos moram em `domain/sheet/character_facts.go`, e cada um diz UMA VEZ
  o que muda na ficha em memória (`ApplyCharacterFact`), sem conhecer tabela.
  Para gravar, o `character/sheet_tables.go` põe a ficha de ANTES e a de
  DEPOIS do fato em linhas, e só as que diferem se escrevem
  (`db.SheetRows.Write`): por isso a ficha refeita e as tabelas não têm como
  divergir. Cada coluna se liga a um campo da ficha uma vez só, nas duas
  direções, e a coluna nova que ninguém ligou é acusada pelo
  `TestEverySheetColumnHasAField`. Os fatos de ficha INTEIRA (a gênese, o
  nascimento, a cópia, a migração e o retrato) guardam as linhas como as
  tabelas as têm, e moram no `character/whole_sheet_facts.go`. O que pende de
  um item ou de um efeito mora dentro dele, e sai com ele; o filho se apaga
  antes do pai, e o apagar que a chave estrangeira levaria adiante é recusado. A versão da ficha, `characters.updatedAt`, é o carimbo do
  envelope (`recordedAt`), e não um campo do fato. O dano nasce no funil dos poços
  (`savePools`), por onde passa todo PV e PM da ficha: o gesto da ficha e o da
  Mesa gravam o `damage-set` pelo mesmo lugar, sem que nenhum dos dois o nomeie.
  As poças temporárias têm o par delas: o dreno (`Decision.drain`) grava o que
  sobrou e o que esvaziou, e a perda desfeita devolve a poça como era, com o id
  que tinha. Os efeitos ativos passam pelos decisores do
  `domain/sheet/effect_write.go`, e o fato que ABRE um efeito decide o id
  dele (`db.SheetRows.NextID`). O efeito que sai leva junto as cargas e os
  aprimoramentos, e, se mantinha a montaria chamada, o desmontar vira fato
  antes dele. Os situacionais, os usos de poder e as posturas passam pelos do
  `domain/sheet/play_write.go`, e o fato é só o que muda: a duração que acaba
  desliga os situacionais que estavam ligados, e não a lista do catálogo. Os
  gestos da mochila e do item escolhido decidem na `Decision`
  (`domain/sheet/bag_decisions.go`, `bag_consume.go`,
  `chosen_item_decisions.go` e `item_choice_decisions.go`), e as doses do golpe
  passam pelos do `domain/sheet/item_write.go`, que leem a arma para saber de
  que ficha é o fato; o item que sai leva o que pende dele. O grimório e as perícias passam pelos do
  `domain/sheet/spellbook_facts.go` e do `expertise_facts.go`: a magia e a
  perícia são achadas pelo nome, e o fato leva o id da linha; o decisor lê a
  linha e decide o treino invertido e a recusa de apagar a perícia do livro. A
  perícia inventada de nome repetido se recusa na ficha refeita, e a chave
  única do banco fica como último recurso. A forma selvagem passa pelos do
  `domain/sheet/wild_shape_facts.go`, e a forma desfeita, pelo jogador ou
  pela inconsciência, leva a segunda junto. Os poderes
  concedidos mudam como conjunto (`sheet.Decision.WriteChoices`), e o conjunto igual ao
  gravado não é fato. As escolhas de nível passam pelos do
  `domain/sheet/level_choice_facts.go`: o gesto grava o fato dele, com as
  linhas e o nível da ficha, e a situação das escolhas (`PlaceLevelChoices`),
  que roda depois de todo gesto e no boot, grava o dela só quando muda a
  ficha. O degrau de nível se fecha numa regra só (`SettleLevelChange`): a
  situação, o treino e as proficiências das escolhas que saíram, e o PV que
  segue o máximo da ficha que a decisão já tem. O treinamento (p277) passa pelos do
  `domain/sheet/training_facts.go`: a linha do poder treinado mora desde já no
  próximo nível, e subir na classe do treino o encerra no mesmo
  `ClassLevelSet`. Outra mudança de nível o perde com o `TrainingLost`. Na mesa em que o treino não acaba ao
  subir, o `TrainingCarried` vem depois do `ClassLevelSet` e abre o do nível seguinte. Os campos da ficha passam pelos do
  `domain/sheet/character_field_facts.go`, que comparam com a linha da ficha
  refeita e gravam só o que mudou. Todo gesto da ficha grava as tabelas pelo
  fato; o nascimento e a cópia, pelo fato da ficha inteira.
- **Cada campanha tem a sua linha do tempo**, com ela como dona
  (`journal.CampaignTimeline`), e a mesma máquina de linhas: os fatos moram em
  `app/campaign/campaign_facts.go`, cada um diz UMA VEZ o que muda nas linhas
  (`db.RowChange`), e a mesma lista é gravada nas tabelas e aplicada à
  campanha refeita (`ApplyCampaignFact`), que guarda as linhas (`db.RowState`). A máquina é a FAMÍLIA DE LINHAS
  (`db.RowFamily`: `db.SheetRows` e `db.CampaignRows`), que conhece as tabelas
  da família pelo esquema — a gênese, a gravação e o id da linha nova
  (`NextID`); a tabela sem chave primária é recusada, porque é pela chave que
  o estado refeito separa as linhas do dono. O
  comando refaz a campanha a partir do último fato de campanha inteira (a
  gênese, a abertura ou o retrato) e a guarda no gesto; quem refaz e grava é
  o REGISTRO dela (`campaignRecorder`, abaixo). O comando confere o dono
  nessa mesma campanha refeita, antes da transação, pela regra do
  `session.OwnerRefusal`, e a recebe pelo `decideOnCampaign`, que decide de
  novo quando a linha do tempo anda; o que ele DECIDE — o NPC existe, a regra existe, o personagem está sentado, qual
  convite vale, qual lugar tem aquele nome — vem da campanha refeita. A
  campanha começa pela abertura (`campaign-opened`), a de antes do diário
  ganha a gênese no boot (`Commands.RecordMissingGeneses`). A bancada abre a
  campanha e grava regra, melhoria, NPC e convite pelos comandos
  (`campaign.Commands`): o arranjo cru montava estado que o app não produz, e
  a linha do tempo que ele recomeçava nunca tinha sido fato. Fica cru o que
  nenhum comando grava — o valor que a errata tirou do livro —, e o sentar à
  mesa da bancada (`seedMember`), que senta sem as travas do `Seat`; depois
  deles a linha do tempo recomeça (`restartCampaignTimelineOf`). O token do convite mora no fato
  ([ADR 0013](../../adr/0013-o-convite-da-campanha-mora-no-fato.md)), e o
  acervo de lugares é da campanha, e não do tabuleiro: a aba recebe dele a
  cena ao reabrir e o arquivar ao encerrar.
- **Toda dona grava e refaz a linha do tempo pelo mesmo REGISTRO**
  (`journal.Recorder`; ver **registro** no GLOSSARY). A ficha
  (`sheetRecorder`), a campanha (`campaignRecorder`), a sessão
  (`sessionRecorder`) e a aba do tabuleiro (`boardRecorder`) só declaram o que é delas — como começam, como se lê, se
  aplica e se projeta um fato, como se retratam —, e o resto é um só, para elas
  não divergirem no que garantem. A projeção da sessão e a da aba são uma coluna com o estado
  inteiro, e por isso quem a grava é o `Record` do retrato, uma vez por gesto, e
  não cada fato. O caso do registro, sobre um estado de brinquedo, mora no
  `infra/journal`; cada dona prova a dela pela linha do tempo de ouro.
- **O decisor da ficha decide sobre a ficha REFEITA, e a tela lê as
  tabelas.** O gesto é uma transação, e refaz a ficha UMA vez: o primeiro
  decisor a refaz da linha do tempo a partir do último fato de ficha inteira
  — o retrato, a gênese, o nascimento, a cópia ou a migração
  (`sheetRecorder.Load`) —, e o gesto aberto a guarda
  (`journal.KeepInGesture`). Todo decisor seguinte age sobre ela, e cada fato
  gravado também se aplica a ela: toda gravação na linha do tempo da ficha —
  os fatos dos decisores, o retrato, o começo e a migração — passa pelo
  registro, e é por ser o único que a ficha guardada continua sendo a linha
  do tempo. Quem garante que ela é a atual é a transação, que põe um gesto
  atrás do outro. O comando que já é caso de uso (`character.Commands`,
  [ADR 0017](../../adr/0017-comando-na-aplicacao-regra-no-dominio.md)) decide
  FORA dela, sobre uma `sheet.Decision` — a ficha refeita pelo pool de
  leitura e os fatos já decididos —, e grava tudo de uma vez pelo
  `character.RecordDecision`, que confere a posição que ela viu; quando a linha
  do tempo anda, o `decideOnSheet` decide de novo. A regra que precisa do
  agregado da ficha como os passos anteriores a deixaram — as escolhas de
  nível sobre o nível novo — o remonta da cópia (`Decision.Sheet`), com o
  que a campanha diz lido uma vez ao abrir a decisão (`DecideOnSheet`). A
  linha nova ganha um **id da decisão**, para o passo seguinte a achar, e
  a gravação o troca pelo da tabela em todo fato que o cita — o comando que
  cria devolve o da tabela, que a decisão gravada responde
  (`Decision.RecordedID`);
  o gesto de dentro desfeito pelo ponto de retorno esvazia o que o gesto
  guardava, e o decisor seguinte refaz a ficha do banco. A gravação que
  cruza um múltiplo do `journal.PortraitEvery` acrescenta o retrato, para
  refazer não ler a linha desde o começo. O gesto monta o agregado pelo
  `character.Reads.RebuiltSheet` — o do `app/` e o comando da folha, que o monta para
  cobrar a ação do turno e o entrega ao caso de uso —, e a página, pelo
  `character.Reads.Sheet`: os dois, e a decisão, montam pelo mesmo `sheet.Assemble`, e só
  o produtor da `sheet.CharacterState` difere (`sheetFromTables` ou a ficha refeita). Na folha, só a
  página chama o `LoadCharacter`, e o `TestNoSheetCommandDecidesOnTheTables`
  cobra. Dentro do
  decisor, das tabelas só se lê o índice — se o efeito pedido é de
  outra ficha — e o que não é da ficha, como as regras da campanha. Quem cobra que as duas portas montam a
  mesma ficha é o `TestTheRebuiltSheetIsTheSheetTheScreenDraws`, sobre a
  semente, e o `TestThePlayStateOfTheRebuiltSheetIsTheOneOnTheTables`, sobre
  o estado de jogo, que a semente não tem.
- **Migração de dados que muda linhas da ficha MARCA cada ficha que tocou**,
  inserindo o id em `pending_character_migrations` na mesma migração. A
  escrita da migração vai às tabelas, e o decisor lê a ficha refeita: sem a
  marca, ele decidiria sobre a ficha de antes da migração enquanto a tela
  mostra a de depois. O boot grava, para cada marcada, a ficha inteira como
  ficou (`character-migrated`, pelo `character.RecordPendingMigrations`),
  depois da gênese e antes de qualquer decisor, e apaga a marca no mesmo
  gesto. Migração que só cria tabela vazia não marca nada. A que preenche
  dado existente marca, e a que acrescenta coluna com `DEFAULT` diferente do
  zero também: a ficha refeita, que não tem a coluna, a lê como o zero do Go.
  A que renomeia um valor que os fatos também carregam (a flag da postura
  virou o ID do poder) reescreve o `payload` deles E marca: a reescrita
  mantém a história legível com o nome novo, e a marca garante que a ficha
  refeita seja a das tabelas mesmo onde a reescrita de texto não alcançou.
- **As linhas do tempo da sessão e das abas são uma só quando lidas juntas**:
  os fatos da sessão por `sessionId`, na ordem do `id`. O `id` é um contador do
  banco inteiro, e o SQLite grava uma transação por vez, então a ordem dele é
  a dos commits.
- **O que o `applyTo` de um fato faz é contrato.** O fato de ontem é refeito
  com o código de hoje: mudar o efeito dele muda a história de toda sessão.
  Comportamento novo ganha `kind` novo, e o `kind` velho continua sendo lido.
  Quem cobra são as linhas do tempo de ouro, a da sessão
  (`domain/live/testdata/`), a do tabuleiro (`domain/board/testdata/`), a da
  ficha (`app/character/testdata/`) e a da campanha (`app/campaign/testdata/`), com um passo por `kind` e o estado que ele
  deixava: os passos só se acrescentam.
- **O nome de uma parte é o do JSON da coluna**, e a história não tem formato
  próprio (o porquê está no APRENDIZADOS.md). Renomear um campo da sessão ou
  do tabuleiro, de cima ou de dentro, vem com uma migração que reescreve a
  coluna (`sessions.runtimeState`, `open_boards.state`) e o payload dos
  `facts`, com backup do banco de produção antes; o passo do ouro muda no
  mesmo commit. Cada ouro tem um passo com toda parte preenchida, e os
  guardas das partes (`TestEverySessionPartIsInTheGoldenTimeline`,
  `TestEveryBoardPartIsInTheGoldenTimeline`) reprovam a parte que ficar sem
  passo. A máquina das partes é o `domain/parts`.
- **A sessão começa pela abertura** (`session-opened`), gravada no comando que
  a cria (`session.RecordOpened`). A de antes do diário ganha a gênese no boot
  (`session.Boot`), e a que tem uma linha do tempo que não refaz a sessão
  gravada ganha o retrato dela: enquanto o diário não alcançava todo gesto, um
  gesto sem fato mudava só a coluna. Na bancada, a sessão escrita crua recomeça
  a linha pelo `restartSessionTimelineOf`.
- **A aba do tabuleiro começa pela gênese, ao abrir**, e a aberta antes do
  diário a ganha no boot (`boards.Boot`), com a regra da sessão: a que não refaz o
  mapa gravado ganha o retrato dele.
- **A ficha começa por um fato explícito**: o nascimento e a cópia ao entrar
  na campanha gravam o fato deles (`character.RecordBirth`, `character.RecordCopy`),
  com a ficha inteira lida de volta no mesmo gesto, e a ficha de antes do
  diário ganha a gênese no boot (`character.RecordMissingGeneses`, antes da
  situação das escolhas de nível, que grava fato). Por isso o fato sobre a
  ficha sem linha do tempo recusa: ela escapou dos três, e uma gênese gravada
  ali a esconderia. Na bancada, a ficha semeada crua ganha a gênese pelo
  `recordGenesisOf` depois da última escrita crua, e a escrita crua DEPOIS
  da gênese recomeça a linha do tempo (`restartStartedTimelineOf`): sem isso,
  o decisor, que lê a ficha refeita, não a vê.
- **Quem fez sai da borda**: o `withUser` do `serve/api` põe a conta no
  contexto do pedido e, pelo `journal.WithActor`, no do diário. O caso de uso
  não recebe a conta por parâmetro. Trabalho de fundo grava fato sem autor.
- **Apagar a sessão apaga a história dela**: o dono do fato é uma coluna com
  chave estrangeira em cascata, e não só o nome da linha do tempo.
- **Quem cobra é o `TestEveryProjectionWriteCommitsWithItsFact`**, pendurado
  no mesmo gancho do detector de gravação sem evento: ele julga o COMMIT, e
  acusa a projeção gravada sem fato, com o fato em outro commit ou com um fato
  que não a grava. O `factCoverage` diz, por tipo de fato, as tabelas e as
  colunas que a aplicação dele grava, e o tipo que não está lá é acusado pelo
  nome. O que o ponto de retorno de um gesto aninhado desfez não conta: o
  `journal` avisa cada passo dele ao observador do pedido
  (`journal.WithSavepointObserver`), e o guarda esquece o que se gravou
  depois do ponto desfeito. O carimbo puro da ficha — a escrita de
  `characters` que só muda o `updatedAt`, feita pela regra da mesa que muda
  a conta ou pelo ataque que a mesa paga, para a ficha aberta se repedir —
  é aviso de versão, e não dado, e não pede fato. Não há linha de base: o
  pedido que grava a projeção sem fato reprova pelo nome da rota, também na
  suíte filtrada. As projeções que ele cobre estão no `journaledProjections`,
  e uma projeção nova entra lá com os gestos dela já gravando o fato. A aba,
  a ficha e a campanha contam também ao nascer e ao morrer; a sessão, só ao
  mudar. O commit em que a ficha só morre, junto do personagem, não deve fato,
  e o em que a campanha morre inteira também não: apagar a campanha apaga a
  história dela pela cascata.
