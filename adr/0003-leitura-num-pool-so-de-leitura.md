# 0003 — A leitura é especializada e sai de um pool só de leitura, sem trava

- **Status:** Aceita
- **Data:** 2026-12-17

## Contexto

É o lado de LEITURA do CQRS deste projeto. Com o SQLite em WAL, a leitura já
não espera o escritor. Mas ela usa o mesmo pool de quem escreve, e nada impede
uma leitura de gravar: a regra "a leitura não escreve" só existe no olho de
quem revisa.

O dono já tinha decidido duas coisas sobre a forma da leitura:

- **um leitor genérico por tabela não serve**: ele lê o que a necessidade não
  pede e obriga o app a montar o resto. Cada necessidade tem a consulta SQL
  dela;
- **ordenar é do banco**: o banco é especializado nisso, e o app só pede a
  leitura na ordem de que precisa.

## Decisão

1. **A leitura sai de um pool próprio, aberto com `query_only`.** Ela nunca
   abre transação de escrita, nunca espera o `BEGIN IMMEDIATE` de um comando, e
   o SQLite recusa qualquer gravação que ela tente.
2. **Cada necessidade tem a consulta dela**: o filtro, o recorte e a ordem
   moram no SQL, e não no Go depois da leitura.
3. **A leitura não muda estado nenhum**, nem em memória: o que ela precisa
   refazer, refaz numa cópia.
4. **O comando não usa este pool.** O que o comando lê para decidir, lê dentro
   da própria transação (ver [0002](0002-comando-numa-transacao-publica-evento-depois-do-commit.md)
   e [0004](0004-o-estado-do-jogo-se-projeta-dos-fatos.md)).

## Consequências

- "A leitura não grava" passa a ser garantido pela ferramenta, e não por
  guarda: a gravação feita pelo pool de leitura é erro do SQLite.
- A leitura que precisa de várias consultas coerentes entre si pode abrir uma
  transação de LEITURA no mesmo pool: no WAL ela vê um retrato do banco e não
  trava o escritor.
- O tipo de leituras de cada assunto recebe só este pool, e o de comandos só a
  transação (ver [0005](0005-nomes-de-comando-leitura-fato-e-evento.md)): o
  compilador separa os dois lados.
- Onde o código ainda não segue: o pool de leitura existe, e o
  `journal.GestureTx` o entrega fora de comando; mas os tipos de leituras por
  assunto ainda não, e a leitura chega pelos mesmos tipos que gravam.

## Caminhos não tomados

- **O mesmo pool, sem transação**: muda menos, mas a leitura que grava passa
  sem ninguém ver.
- **Um leitor tipado por tabela**: recusado pelo dono; lê demais, e a montagem
  volta para o app.
- **Ordenar no app**: o banco ordena com o índice; o app ordenaria depois de
  ler tudo.
